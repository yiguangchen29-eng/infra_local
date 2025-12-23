package vm

import (
	"context"

	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/fc"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/network"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/template"
	sbxlogger "github.com/e2b-dev/infra/packages/shared/pkg/logger/sandbox"
	"github.com/e2b-dev/infra/packages/shared/pkg/utils"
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

// FirecrackerWrapper wraps fc.Process to implement VMProcess
type FirecrackerWrapper struct {
	*fc.Process
}

// Create implements VMProcess.Create
func (f *FirecrackerWrapper) Create(
	ctx context.Context,
	metadata sbxlogger.SandboxMetadata,
	vCPUCount int64,
	memoryMB int64,
	hugePages bool,
	options fc.ProcessOptions,
) error {
	return f.Process.Create(ctx, metadata, vCPUCount, memoryMB, hugePages, options)
}

// Resume implements VMProcess.Resume
func (f *FirecrackerWrapper) Resume(
	ctx context.Context,
	metadata sbxlogger.SandboxMetadata,
	uffdSocketPath string,
	snapfile template.File,
	uffdReady chan struct{},
	slot *network.Slot,
) error {
	return f.Process.Resume(ctx, metadata, uffdSocketPath, snapfile, uffdReady, slot)
}

// Stop implements VMProcess.Stop
func (f *FirecrackerWrapper) Stop(ctx context.Context) error {
	return f.Process.Stop(ctx)
}

// Pause implements VMProcess.Pause
func (f *FirecrackerWrapper) Pause(ctx context.Context) error {
	return f.Process.Pause(ctx)
}

// CreateSnapshot implements VMProcess.CreateSnapshot
func (f *FirecrackerWrapper) CreateSnapshot(ctx context.Context, snapfilePath, memfilePath string) error {
	return f.Process.CreateSnapshot(ctx, snapfilePath, memfilePath)
}

// Pid implements VMProcess.Pid
func (f *FirecrackerWrapper) Pid() (int, error) {
	return f.Process.Pid()
}

// GetExit implements VMProcess.GetExit
func (f *FirecrackerWrapper) GetExit() *utils.ErrorOnce {
	return f.Process.Exit
}

// GetVersions implements VMProcess.GetVersions
func (f *FirecrackerWrapper) GetVersions() fc.FirecrackerVersions {
	return f.Process.Versions
}

// NewFirecrackerWrapper creates a new wrapper for fc.Process
func NewFirecrackerWrapper(p *fc.Process) VMProcess {
	return &FirecrackerWrapper{Process: p}
}
