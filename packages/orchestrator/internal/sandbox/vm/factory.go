// Package vm provides VM provider factory for selecting between Firecracker and QEMU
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
	"github.com/e2b-dev/infra/packages/shared/pkg/logger"
	"github.com/e2b-dev/infra/packages/shared/pkg/storage"
	"github.com/e2b-dev/infra/packages/shared/pkg/telemetry"
)

// Factory creates VM processes based on configuration
type Factory struct {
	config   cfg.BuilderConfig
	provider ProviderType
}

// NewFactory creates a new VM factory
func NewFactory(config cfg.BuilderConfig) (*Factory, error) {
	provider, err := SelectProvider(context.Background(), config.VMProvider)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize VM provider: %w", err)
	}

	return &Factory{
		config:   config,
		provider: provider,
	}, nil
}

// Provider returns the selected provider type
func (f *Factory) Provider() ProviderType {
	return f.provider
}

// IsFirecracker returns true if using Firecracker backend
func (f *Factory) IsFirecracker() bool {
	return f.provider == ProviderFirecracker
}

// IsQEMU returns true if using QEMU backend
func (f *Factory) IsQEMU() bool {
	return f.provider == ProviderQEMU
}

// SupportsSnapshots returns true if the provider supports fast snapshots
func (f *Factory) SupportsSnapshots() bool {
	// Firecracker has full snapshot support
	// QEMU snapshot support is limited in development mode
	return f.provider == ProviderFirecracker
}

// RequiresSudo returns true if the provider requires root privileges
func (f *Factory) RequiresSudo() bool {
	if f.provider == ProviderFirecracker {
		return true
	}
	// QEMU may not require sudo depending on configuration
	return runtime.GOOS == "linux" && isKVMAvailable()
}

// GetInfo returns information about the selected provider
func (f *Factory) GetInfo() map[string]interface{} {
	info := GetPlatformInfo()
	return map[string]interface{}{
		"provider":           string(f.provider),
		"os":                 info.OS,
		"arch":               info.Arch,
		"acceleration":       info.AccelerationType,
		"supports_snapshots": f.SupportsSnapshots(),
		"requires_sudo":      f.RequiresSudo(),
	}
}

// CreateProcess creates a new VM process based on the factory's provider
func (f *Factory) CreateProcess(
	ctx context.Context,
	execCtx context.Context,
	slot *network.Slot,
	files *storage.SandboxFiles,
	fcVersions fc.FirecrackerVersions,
	rootfsProviderPath string,
	rootfsPaths fc.RootfsPaths,
) (VMProcess, error) {
	telemetry.SetAttributes(ctx,
		attribute.String("vm.provider", string(f.provider)),
		attribute.String("vm.os", runtime.GOOS),
	)

	switch f.provider {
	case ProviderFirecracker:
		if runtime.GOOS != "linux" {
			return nil, fmt.Errorf("Firecracker is only supported on Linux. Current OS: %s. Set E2B_VM_PROVIDER=qemu to use QEMU instead", runtime.GOOS)
		}

		fcProcess, err := fc.NewProcess(
			ctx,
			execCtx,
			f.config,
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
			zap.String("sandbox_id", files.SandboxID),
			zap.String("firecracker_version", fcVersions.FirecrackerVersion),
			zap.String("kernel_version", fcVersions.KernelVersion),
		)

		return NewFirecrackerWrapper(fcProcess), nil

	case ProviderQEMU:
		qemuVersions := qemu.Versions{
			KernelVersion: fcVersions.KernelVersion,
			QEMUVersion:   fcVersions.FirecrackerVersion, // Reuse for compatibility
		}

		qemuProcess, err := qemu.NewProcess(
			ctx,
			execCtx,
			f.config,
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
			zap.String("kernel_version", qemuVersions.KernelVersion),
			zap.String("os", runtime.GOOS),
		)

		return NewQEMUWrapper(qemuProcess, qemuVersions), nil

	default:
		return nil, fmt.Errorf("unknown VM provider: %s", f.provider)
	}
}
