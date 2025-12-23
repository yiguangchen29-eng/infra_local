// Package vm provides unified VM process abstraction
package vm

import (
	"context"

	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/network"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/template"
	sbxlogger "github.com/e2b-dev/infra/packages/shared/pkg/logger/sandbox"
	"github.com/e2b-dev/infra/packages/shared/pkg/utils"
)

// VMProcess is the unified interface for VM processes (Firecracker and QEMU)
type VMProcess interface {
	// Stop terminates the VM process
	Stop(ctx context.Context) error

	// Pause pauses the VM
	Pause(ctx context.Context) error

	// CreateSnapshot creates a snapshot of the VM state
	CreateSnapshot(ctx context.Context, snapfilePath, memfilePath string) error

	// Pid returns the process ID
	Pid() (int, error)

	// Exit returns the exit handler
	Exit() *utils.ErrorOnce
}

// VMCreateProcess is a VM process that can create new VMs
type VMCreateProcess interface {
	VMProcess

	// Create starts a new VM with the given configuration
	Create(
		ctx context.Context,
		metadata sbxlogger.SandboxMetadata,
		vCPUCount int64,
		memoryMB int64,
		hugePages bool,
		options interface{},
	) error
}

// VMResumeProcess is a VM process that can resume from snapshots
type VMResumeProcess interface {
	VMProcess

	// Resume restores a VM from a snapshot
	Resume(
		ctx context.Context,
		metadata sbxlogger.SandboxMetadata,
		uffdSocketPath string,
		snapfile template.File,
		uffdReady chan struct{},
		slot *network.Slot,
	) error
}

// FullVMProcess combines create and resume capabilities
type FullVMProcess interface {
	VMCreateProcess
	VMResumeProcess
}
