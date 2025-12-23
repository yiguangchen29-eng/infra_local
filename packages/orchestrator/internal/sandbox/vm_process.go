package sandbox

import (
	"context"
	"fmt"
	"runtime"

	"go.uber.org/zap"

	"github.com/e2b-dev/infra/packages/orchestrator/internal/cfg"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/fc"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/network"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/qemu"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/template"
	"github.com/e2b-dev/infra/packages/shared/pkg/logger"
	sbxlogger "github.com/e2b-dev/infra/packages/shared/pkg/logger/sandbox"
	"github.com/e2b-dev/infra/packages/shared/pkg/storage"
	"github.com/e2b-dev/infra/packages/shared/pkg/utils"
)

// VMProviderType defines the type of VM provider
type VMProviderType string

const (
	// VMProviderFirecracker uses Firecracker (Linux only)
	VMProviderFirecracker VMProviderType = "firecracker"
	// VMProviderQEMU uses QEMU (cross-platform)
	VMProviderQEMU VMProviderType = "qemu"
)

// VMProcess defines the interface for VM process management
// This interface is implemented by both Firecracker and QEMU processes
type VMProcess interface {
	// Create starts a new VM with the given configuration
	Create(
		ctx context.Context,
		metadata sbxlogger.SandboxMetadata,
		vCPUCount int64,
		memoryMB int64,
		hugePages bool,
		options fc.ProcessOptions,
	) error

	// Resume restores a VM from a snapshot
	Resume(
		ctx context.Context,
		metadata sbxlogger.SandboxMetadata,
		uffdSocketPath string,
		snapfile template.File,
		uffdReady chan struct{},
		slot *network.Slot,
	) error

	// Stop terminates the VM process
	Stop(ctx context.Context) error

	// Pause pauses the VM execution
	Pause(ctx context.Context) error

	// CreateSnapshot creates a VM state snapshot
	CreateSnapshot(ctx context.Context, snapfilePath, memfilePath string) error

	// Pid returns the process ID of the VM
	Pid() (int, error)

	// GetExit returns the exit handler for monitoring process termination
	GetExit() *utils.ErrorOnce

	// GetVersions returns the VM binary versions
	GetVersions() fc.FirecrackerVersions
}

// fcProcessAdapter adapts *fc.Process to implement VMProcess
type fcProcessAdapter struct {
	*fc.Process
}

// GetExit implements VMProcess.GetExit
func (f *fcProcessAdapter) GetExit() *utils.ErrorOnce {
	return f.Exit
}

// GetVersions implements VMProcess.GetVersions
func (f *fcProcessAdapter) GetVersions() fc.FirecrackerVersions {
	return f.Versions
}

// wrapFCProcess wraps a Firecracker process to implement VMProcess
func wrapFCProcess(p *fc.Process) VMProcess {
	return &fcProcessAdapter{Process: p}
}

// qemuProcessAdapter adapts *qemu.Process to implement VMProcess
type qemuProcessAdapter struct {
	*qemu.Process
	versions qemu.Versions
}

// Create implements VMProcess.Create for QEMU
func (q *qemuProcessAdapter) Create(
	ctx context.Context,
	metadata sbxlogger.SandboxMetadata,
	vCPUCount int64,
	memoryMB int64,
	hugePages bool,
	options fc.ProcessOptions,
) error {
	qemuOpts := qemu.ProcessOptions{
		IoEngine:            options.IoEngine,
		InitScriptPath:      options.InitScriptPath,
		KernelLogs:          options.KernelLogs,
		SystemdToKernelLogs: options.SystemdToKernelLogs,
		KvmClock:            options.KvmClock,
		Stdout:              options.Stdout,
		Stderr:              options.Stderr,
	}
	return q.Process.Create(ctx, metadata, vCPUCount, memoryMB, hugePages, qemuOpts)
}

// GetExit implements VMProcess.GetExit for QEMU
func (q *qemuProcessAdapter) GetExit() *utils.ErrorOnce {
	return q.Process.Exit
}

// GetVersions implements VMProcess.GetVersions for QEMU
func (q *qemuProcessAdapter) GetVersions() fc.FirecrackerVersions {
	return fc.FirecrackerVersions{
		KernelVersion:      q.versions.KernelVersion,
		FirecrackerVersion: q.versions.QEMUVersion,
	}
}

// wrapQEMUProcess wraps a QEMU process to implement VMProcess
func wrapQEMUProcess(p *qemu.Process, versions qemu.Versions) VMProcess {
	return &qemuProcessAdapter{Process: p, versions: versions}
}

// getVMProvider returns the VM provider type based on configuration
func getVMProvider(config cfg.BuilderConfig) VMProviderType {
	switch config.VMProvider {
	case "qemu":
		return VMProviderQEMU
	case "firecracker", "":
		return VMProviderFirecracker
	default:
		// Auto-select based on platform
		if runtime.GOOS == "linux" {
			return VMProviderFirecracker
		}
		return VMProviderQEMU
	}
}

// createVMProcess creates a VM process based on configuration
// Returns either a Firecracker or QEMU process wrapped in VMProcess interface
func createVMProcess(
	ctx context.Context,
	execCtx context.Context,
	config cfg.BuilderConfig,
	slot *network.Slot,
	files *storage.SandboxFiles,
	fcVersions fc.FirecrackerVersions,
	rootfsProviderPath string,
	rootfsPaths fc.RootfsPaths,
) (VMProcess, error) {
	provider := getVMProvider(config)

	switch provider {
	case VMProviderFirecracker:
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
			rootfsProviderPath,
			rootfsPaths,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create Firecracker process: %w", err)
		}

		logger.L().Info(ctx, "Created Firecracker VM process",
			zap.String("sandbox_id", files.SandboxID))

		return wrapFCProcess(fcProcess), nil

	case VMProviderQEMU:
		qemuVersions := qemu.Versions{
			KernelVersion: fcVersions.KernelVersion,
			QEMUVersion:   fcVersions.FirecrackerVersion,
		}

		qemuProcess, err := qemu.NewProcess(
			ctx,
			execCtx,
			config,
			slot,
			files,
			qemuVersions,
			rootfsProviderPath,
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

		return wrapQEMUProcess(qemuProcess, qemuVersions), nil

	default:
		return nil, fmt.Errorf("unknown VM provider: %s", provider)
	}
}

// isQEMUEnabled returns true if QEMU is the configured VM provider
func isQEMUEnabled(config cfg.BuilderConfig) bool {
	return getVMProvider(config) == VMProviderQEMU
}
