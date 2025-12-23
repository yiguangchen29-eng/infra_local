package vm

import (
	"context"
	"fmt"
	"runtime"

	"go.opentelemetry.io/otel/attribute"
	"go.uber.org/zap"

	"github.com/e2b-dev/infra/packages/orchestrator/internal/cfg"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/fc"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/network"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/qemu"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/template"
	"github.com/e2b-dev/infra/packages/shared/pkg/logger"
	sbxlogger "github.com/e2b-dev/infra/packages/shared/pkg/logger/sandbox"
	"github.com/e2b-dev/infra/packages/shared/pkg/storage"
	"github.com/e2b-dev/infra/packages/shared/pkg/telemetry"
	"github.com/e2b-dev/infra/packages/shared/pkg/utils"
)

// VMVersions stores version information for VM binaries
type VMVersions struct {
	KernelVersion  string
	VMVersion      string // Firecracker or QEMU version
}

// UnifiedProcess wraps either Firecracker or QEMU process
type UnifiedProcess struct {
	provider ProviderType
	fc       *fc.Process
	qemu     *qemu.Process
}

// NewUnifiedProcess creates a new unified VM process based on the configured provider
func NewUnifiedProcess(
	ctx context.Context,
	execCtx context.Context,
	config cfg.BuilderConfig,
	slot *network.Slot,
	files *storage.SandboxFiles,
	fcVersions fc.FirecrackerVersions,
	rootfsPath string,
	rootfsPaths fc.RootfsPaths,
) (*UnifiedProcess, error) {
	provider := GetProviderFromConfig(config.VMProvider)

	telemetry.SetAttributes(ctx,
		attribute.String("vm.provider", string(provider)),
		attribute.String("vm.os", runtime.GOOS),
	)

	switch provider {
	case ProviderFirecracker:
		if runtime.GOOS != "linux" {
			return nil, fmt.Errorf("Firecracker is only supported on Linux. Set E2B_VM_PROVIDER=qemu for %s", runtime.GOOS)
		}

		fcProcess, err := fc.NewProcess(
			ctx,
			execCtx,
			config,
			slot,
			files,
			fcVersions,
			rootfsPath,
			rootfsPaths,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create Firecracker process: %w", err)
		}

		logger.L().Info(ctx, "Created Firecracker VM process",
			zap.String("sandbox_id", files.SandboxID))

		return &UnifiedProcess{
			provider: ProviderFirecracker,
			fc:       fcProcess,
		}, nil

	case ProviderQEMU:
		qemuVersions := qemu.Versions{
			KernelVersion: fcVersions.KernelVersion,
			QEMUVersion:   fcVersions.FirecrackerVersion, // Reuse version field
		}

		qemuProcess, err := qemu.NewProcess(
			ctx,
			execCtx,
			config,
			slot,
			files,
			qemuVersions,
			rootfsPath,
			qemu.RootfsPaths{
				TemplateVersion: rootfsPaths.TemplateVersion,
				TemplateID:      rootfsPaths.TemplateID,
				BuildID:         rootfsPaths.BuildID,
			},
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create QEMU process: %w", err)
		}

		logger.L().Info(ctx, "Created QEMU VM process",
			zap.String("sandbox_id", files.SandboxID),
			zap.String("os", runtime.GOOS))

		return &UnifiedProcess{
			provider: ProviderQEMU,
			qemu:     qemuProcess,
		}, nil

	default:
		return nil, fmt.Errorf("unknown VM provider: %s", provider)
	}
}

// Provider returns the underlying provider type
func (p *UnifiedProcess) Provider() ProviderType {
	return p.provider
}

// Create starts a new VM
func (p *UnifiedProcess) Create(
	ctx context.Context,
	metadata sbxlogger.SandboxMetadata,
	vCPUCount int64,
	memoryMB int64,
	hugePages bool,
	options fc.ProcessOptions,
) error {
	switch p.provider {
	case ProviderFirecracker:
		return p.fc.Create(ctx, metadata, vCPUCount, memoryMB, hugePages, options)
	case ProviderQEMU:
		qemuOpts := qemu.ProcessOptions{
			InitScriptPath:      options.InitScriptPath,
			KernelLogs:          options.KernelLogs,
			SystemdToKernelLogs: options.SystemdToKernelLogs,
			KvmClock:            options.KvmClock,
			Stdout:              options.Stdout,
			Stderr:              options.Stderr,
		}
		return p.qemu.Create(ctx, metadata, vCPUCount, memoryMB, hugePages, qemuOpts)
	default:
		return fmt.Errorf("unknown provider: %s", p.provider)
	}
}

// Resume restores a VM from snapshot
func (p *UnifiedProcess) Resume(
	ctx context.Context,
	metadata sbxlogger.SandboxMetadata,
	uffdSocketPath string,
	snapfile template.File,
	uffdReady chan struct{},
	slot *network.Slot,
) error {
	switch p.provider {
	case ProviderFirecracker:
		return p.fc.Resume(ctx, metadata, uffdSocketPath, snapfile, uffdReady, slot)
	case ProviderQEMU:
		return p.qemu.Resume(ctx, metadata, uffdSocketPath, snapfile, uffdReady, slot)
	default:
		return fmt.Errorf("unknown provider: %s", p.provider)
	}
}

// Stop terminates the VM process
func (p *UnifiedProcess) Stop(ctx context.Context) error {
	switch p.provider {
	case ProviderFirecracker:
		return p.fc.Stop(ctx)
	case ProviderQEMU:
		return p.qemu.Stop(ctx)
	default:
		return fmt.Errorf("unknown provider: %s", p.provider)
	}
}

// Pause pauses the VM
func (p *UnifiedProcess) Pause(ctx context.Context) error {
	switch p.provider {
	case ProviderFirecracker:
		return p.fc.Pause(ctx)
	case ProviderQEMU:
		return p.qemu.Pause(ctx)
	default:
		return fmt.Errorf("unknown provider: %s", p.provider)
	}
}

// CreateSnapshot creates a VM snapshot
func (p *UnifiedProcess) CreateSnapshot(ctx context.Context, snapfilePath, memfilePath string) error {
	switch p.provider {
	case ProviderFirecracker:
		return p.fc.CreateSnapshot(ctx, snapfilePath, memfilePath)
	case ProviderQEMU:
		return p.qemu.CreateSnapshot(ctx, snapfilePath, memfilePath)
	default:
		return fmt.Errorf("unknown provider: %s", p.provider)
	}
}

// Pid returns the process ID
func (p *UnifiedProcess) Pid() (int, error) {
	switch p.provider {
	case ProviderFirecracker:
		return p.fc.Pid()
	case ProviderQEMU:
		return p.qemu.Pid()
	default:
		return 0, fmt.Errorf("unknown provider: %s", p.provider)
	}
}

// Exit returns the exit handler
func (p *UnifiedProcess) Exit() *utils.ErrorOnce {
	switch p.provider {
	case ProviderFirecracker:
		return p.fc.Exit
	case ProviderQEMU:
		return p.qemu.Exit
	default:
		return utils.NewErrorOnce()
	}
}

// GetProviderFromConfig parses provider string from config
func GetProviderFromConfig(provider string) ProviderType {
	switch provider {
	case "qemu":
		return ProviderQEMU
	case "firecracker", "":
		return ProviderFirecracker
	default:
		return ProviderFirecracker
	}
}

// IsQEMUEnabled checks if QEMU is the configured provider
func IsQEMUEnabled(config cfg.BuilderConfig) bool {
	return GetProviderFromConfig(config.VMProvider) == ProviderQEMU
}

// SupportsSnapshots returns true if the current provider supports snapshots
func (p *UnifiedProcess) SupportsSnapshots() bool {
	return p.provider == ProviderFirecracker
}
