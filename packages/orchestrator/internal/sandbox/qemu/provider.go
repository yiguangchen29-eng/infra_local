package qemu

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"

	"go.opentelemetry.io/otel/attribute"

	"github.com/e2b-dev/infra/packages/orchestrator/internal/cfg"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/network"
	"github.com/e2b-dev/infra/packages/shared/pkg/storage"
	"github.com/e2b-dev/infra/packages/shared/pkg/telemetry"
)

// Provider is the QEMU VM provider
type Provider struct {
	config cfg.BuilderConfig
}

// NewProvider creates a new QEMU provider
func NewProvider(config cfg.BuilderConfig) *Provider {
	return &Provider{
		config: config,
	}
}

// Name returns the provider name
func (p *Provider) Name() string {
	return "qemu"
}

// IsSupported checks if QEMU is available on this system
func (p *Provider) IsSupported() bool {
	_, err := exec.LookPath(QEMUBinaryName)
	return err == nil
}

// GetAccelerator returns the best available accelerator for this platform
func (p *Provider) GetAccelerator() AccelType {
	switch runtime.GOOS {
	case "linux":
		// Check for KVM
		if _, err := exec.Command("test", "-c", "/dev/kvm").Run(); err == nil {
			return AccelKVM
		}
		return AccelTCG
	case "darwin":
		return AccelHVF
	case "windows":
		// Check for WHPX
		return AccelWHPX
	default:
		return AccelTCG
	}
}

// NewProcess creates a new QEMU VM process
func (p *Provider) NewProcess(
	ctx context.Context,
	execCtx context.Context,
	slot *network.Slot,
	files *storage.SandboxFiles,
	versions Versions,
	rootfsProviderPath string,
	rootfsPaths RootfsPaths,
) (*Process, error) {
	telemetry.SetAttributes(ctx,
		attribute.String("vm.provider", "qemu"),
		attribute.String("vm.accelerator", string(p.GetAccelerator())),
	)

	return NewProcess(
		ctx,
		execCtx,
		p.config,
		slot,
		files,
		versions,
		rootfsProviderPath,
		rootfsPaths,
	)
}

// CheckRequirements verifies that all QEMU requirements are met
func (p *Provider) CheckRequirements() error {
	// Check QEMU binary
	qemuPath, err := exec.LookPath(QEMUBinaryName)
	if err != nil {
		return fmt.Errorf("QEMU binary not found: %w. Install QEMU: https://www.qemu.org/download/", err)
	}

	// Get QEMU version
	output, err := exec.Command(qemuPath, "--version").Output()
	if err != nil {
		return fmt.Errorf("failed to get QEMU version: %w", err)
	}

	fmt.Printf("QEMU found: %s\n", string(output))

	// Check accelerator availability
	accel := p.GetAccelerator()
	if accel == AccelTCG {
		fmt.Println("Warning: No hardware acceleration available, using TCG (slow software emulation)")
	} else {
		fmt.Printf("Using accelerator: %s\n", accel)
	}

	return nil
}
