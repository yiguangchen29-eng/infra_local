// Package vm provides abstraction layer for different VM backends.
// This allows the orchestrator to run with different virtualization technologies:
// - Firecracker (Linux only, production)
// - QEMU (cross-platform, development)
package vm

import (
	"context"
	"fmt"
	"os"

	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/network"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/template"
	sbxlogger "github.com/e2b-dev/infra/packages/shared/pkg/logger/sandbox"
)

// ProviderType represents the VM provider type
type ProviderType string

const (
	// ProviderFirecracker is the Firecracker microVM provider (Linux only)
	ProviderFirecracker ProviderType = "firecracker"
	// ProviderQEMU is the QEMU provider (cross-platform)
	ProviderQEMU ProviderType = "qemu"
)

// GetProviderType returns the VM provider type from environment variable
func GetProviderType() ProviderType {
	provider := os.Getenv("E2B_VM_PROVIDER")
	switch provider {
	case "qemu":
		return ProviderQEMU
	case "firecracker", "":
		return ProviderFirecracker
	default:
		return ProviderFirecracker
	}
}

// ProcessOptions contains common options for VM process configuration
type ProcessOptions struct {
	// InitScriptPath is the path to the init script that will be executed inside the VM
	InitScriptPath string

	// KernelLogs enables kernel logs output
	KernelLogs bool

	// SystemdToKernelLogs enables systemd logs to console
	SystemdToKernelLogs bool

	// KvmClock enables kvm-clock as clocksource
	KvmClock bool
}

// CreateOptions contains options for creating a new VM
type CreateOptions struct {
	VCPUCount int64
	MemoryMB  int64
	HugePages bool
	Process   ProcessOptions
}

// ResumeOptions contains options for resuming a VM from snapshot
type ResumeOptions struct {
	UffdSocketPath string
	Snapfile       template.File
	UffdReady      chan struct{}
	Slot           *network.Slot
}

// Process represents a running VM process
type Process interface {
	// Create starts a new VM with the given configuration
	Create(ctx context.Context, metadata sbxlogger.LoggerMetadata, opts CreateOptions) error

	// Resume restores a VM from a snapshot
	Resume(ctx context.Context, metadata sbxlogger.SandboxMetadata, opts ResumeOptions) error

	// Stop terminates the VM process
	Stop(ctx context.Context) error

	// Pause pauses the VM
	Pause(ctx context.Context) error

	// CreateSnapshot creates a snapshot of the VM state
	CreateSnapshot(ctx context.Context, snapfilePath, memfilePath string) error

	// Pid returns the process ID
	Pid() (int, error)

	// Exit returns a channel that signals when the process exits
	Exit() <-chan struct{}

	// ExitError returns the error that caused the process to exit
	ExitError() error
}

// Provider creates VM processes
type Provider interface {
	// NewProcess creates a new VM process instance
	NewProcess(ctx context.Context, execCtx context.Context, opts NewProcessOptions) (Process, error)

	// Name returns the provider name
	Name() ProviderType

	// IsSupported checks if this provider is supported on the current platform
	IsSupported() bool
}

// NewProcessOptions contains options for creating a new process
type NewProcessOptions struct {
	Slot               *network.Slot
	RootfsProviderPath string
	KernelVersion      string
	VMVersion          string
}

// ErrProviderNotSupported is returned when the requested provider is not supported
var ErrProviderNotSupported = fmt.Errorf("vm provider not supported on this platform")

// ErrQEMUNotInstalled is returned when QEMU is not installed
var ErrQEMUNotInstalled = fmt.Errorf("QEMU is not installed or not found in PATH")
