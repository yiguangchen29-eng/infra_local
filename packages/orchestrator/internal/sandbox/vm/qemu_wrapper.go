package vm

import (
	"context"
	"fmt"

	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/fc"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/network"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/qemu"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/template"
	sbxlogger "github.com/e2b-dev/infra/packages/shared/pkg/logger/sandbox"
	"github.com/e2b-dev/infra/packages/shared/pkg/utils"
)

// QEMUWrapper wraps qemu.Process to implement VMProcess
type QEMUWrapper struct {
	*qemu.Process
	versions qemu.Versions
}

// Create implements VMProcess.Create
func (q *QEMUWrapper) Create(
	ctx context.Context,
	metadata sbxlogger.SandboxMetadata,
	vCPUCount int64,
	memoryMB int64,
	hugePages bool,
	options fc.ProcessOptions,
) error {
	// Convert fc.ProcessOptions to qemu.ProcessOptions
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

// Resume implements VMProcess.Resume
func (q *QEMUWrapper) Resume(
	ctx context.Context,
	metadata sbxlogger.SandboxMetadata,
	uffdSocketPath string,
	snapfile template.File,
	uffdReady chan struct{},
	slot *network.Slot,
) error {
	return q.Process.Resume(ctx, metadata, uffdSocketPath, snapfile, uffdReady, slot)
}

// Stop implements VMProcess.Stop
func (q *QEMUWrapper) Stop(ctx context.Context) error {
	return q.Process.Stop(ctx)
}

// Pause implements VMProcess.Pause
func (q *QEMUWrapper) Pause(ctx context.Context) error {
	return q.Process.Pause(ctx)
}

// CreateSnapshot implements VMProcess.CreateSnapshot
func (q *QEMUWrapper) CreateSnapshot(ctx context.Context, snapfilePath, memfilePath string) error {
	return q.Process.CreateSnapshot(ctx, snapfilePath, memfilePath)
}

// Pid implements VMProcess.Pid
func (q *QEMUWrapper) Pid() (int, error) {
	return q.Process.Pid()
}

// GetExit implements VMProcess.GetExit
func (q *QEMUWrapper) GetExit() *utils.ErrorOnce {
	return q.Process.Exit
}

// GetVersions implements VMProcess.GetVersions
// Returns a compatible FirecrackerVersions struct for interface compatibility
func (q *QEMUWrapper) GetVersions() fc.FirecrackerVersions {
	return fc.FirecrackerVersions{
		KernelVersion:      q.versions.KernelVersion,
		FirecrackerVersion: q.versions.QEMUVersion, // Store QEMU version in Firecracker field
	}
}

// NewQEMUWrapper creates a new wrapper for qemu.Process
func NewQEMUWrapper(p *qemu.Process, versions qemu.Versions) VMProcess {
	return &QEMUWrapper{
		Process:  p,
		versions: versions,
	}
}

// SupportsSnapshots returns true if the VM provider supports snapshots
// QEMU snapshot support is limited compared to Firecracker
func (q *QEMUWrapper) SupportsSnapshots() bool {
	return false // QEMU snapshot support is experimental
}

// IsQEMU returns true to identify this as a QEMU process
func (q *QEMUWrapper) IsQEMU() bool {
	return true
}

// ErrSnapshotsNotSupported is returned when snapshot operations are attempted on QEMU
var ErrSnapshotsNotSupported = fmt.Errorf("snapshots are not fully supported on QEMU backend")
