package qemu

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"go.uber.org/zap/zapio"

	"github.com/e2b-dev/infra/packages/orchestrator/internal/cfg"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/network"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/socket"
	"github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/template"
	"github.com/e2b-dev/infra/packages/shared/pkg/logger"
	sbxlogger "github.com/e2b-dev/infra/packages/shared/pkg/logger/sandbox"
	"github.com/e2b-dev/infra/packages/shared/pkg/storage"
	"github.com/e2b-dev/infra/packages/shared/pkg/telemetry"
	"github.com/e2b-dev/infra/packages/shared/pkg/utils"
)

var tracer = otel.Tracer("github.com/e2b-dev/infra/packages/orchestrator/internal/sandbox/qemu")

// ProcessOptions contains options for QEMU process configuration
type ProcessOptions struct {
	// IoEngine is the io engine to use for the rootfs drive
	IoEngine *string

	// InitScriptPath is the path to the init script
	InitScriptPath string

	// KernelLogs enables kernel logs output
	KernelLogs bool

	// SystemdToKernelLogs enables systemd logs to console
	SystemdToKernelLogs bool

	// KvmClock enables kvm-clock as clocksource
	KvmClock bool

	// Stdout is the writer for process stdout
	Stdout io.Writer

	// Stderr is the writer for process stderr
	Stderr io.Writer
}

// Process represents a running QEMU VM process
type Process struct {
	Versions Versions

	cmd    *exec.Cmd
	config cfg.BuilderConfig

	qmpSocketPath    string
	serialSocketPath string

	slot               *network.Slot
	providerRootfsPath string
	rootfsPath         string
	kernelPath         string
	files              *storage.SandboxFiles

	Exit *utils.ErrorOnce

	client *Client
}

// NewProcess creates a new QEMU process
func NewProcess(
	ctx context.Context,
	execCtx context.Context,
	config cfg.BuilderConfig,
	slot *network.Slot,
	files *storage.SandboxFiles,
	versions Versions,
	rootfsProviderPath string,
	rootfsPaths RootfsPaths,
) (*Process, error) {
	ctx, childSpan := tracer.Start(ctx, "initialize-qemu", trace.WithAttributes(
		attribute.Int("sandbox.slot.index", slot.Idx),
	))
	defer childSpan.End()

	// Check if QEMU is available
	qemuPath, err := exec.LookPath(versions.QEMUPath())
	if err != nil {
		return nil, fmt.Errorf("QEMU binary not found: %w", err)
	}

	kernelPath := versions.HostKernelPath(config)
	if _, err := os.Stat(kernelPath); err != nil {
		return nil, fmt.Errorf("kernel file not found at %s: %w", kernelPath, err)
	}

	// Determine QMP socket path
	qmpSocketPath := files.SandboxCacheDir(config) + "/qmp.sock"
	serialSocketPath := files.SandboxCacheDir(config) + "/serial.sock"

	telemetry.SetAttributes(ctx,
		attribute.String("sandbox.qemu.path", qemuPath),
		attribute.String("sandbox.qemu.kernel", kernelPath),
	)

	return &Process{
		Versions:           versions,
		Exit:               utils.NewErrorOnce(),
		config:             config,
		qmpSocketPath:      qmpSocketPath,
		serialSocketPath:   serialSocketPath,
		client:             NewClient(qmpSocketPath),
		providerRootfsPath: rootfsProviderPath,
		files:              files,
		slot:               slot,
		kernelPath:         kernelPath,
	}, nil
}

// buildArgs builds the QEMU command line arguments
func (p *Process) buildArgs(
	vCPUCount int64,
	memoryMB int64,
	hugePages bool,
	options ProcessOptions,
) []string {
	args := []string{
		// Machine configuration
		"-machine", p.getMachineType(),
		"-cpu", "host",
		"-smp", fmt.Sprintf("%d", vCPUCount),
		"-m", fmt.Sprintf("%d", memoryMB),

		// Acceleration
		"-accel", p.getAccelType(),

		// Disable graphical output
		"-nographic",
		"-nodefaults",

		// QMP socket for VM management
		"-qmp", fmt.Sprintf("unix:%s,server,nowait", p.qmpSocketPath),

		// Serial console
		"-serial", fmt.Sprintf("unix:%s,server,nowait", p.serialSocketPath),

		// Kernel
		"-kernel", p.kernelPath,

		// Rootfs as virtio block device
		"-drive", fmt.Sprintf("file=%s,format=raw,if=virtio,readonly=off", p.rootfsPath),

		// Entropy device
		"-object", "rng-random,id=rng0,filename=/dev/urandom",
		"-device", "virtio-rng-pci,rng=rng0",

		// Disable default devices
		"-no-user-config",
	}

	// Network configuration
	if p.slot != nil {
		netdev := fmt.Sprintf("tap,id=net0,ifname=%s,script=no,downscript=no", p.slot.TapName())
		device := fmt.Sprintf("virtio-net-pci,netdev=net0,mac=%s", p.slot.TapMAC())
		args = append(args, "-netdev", netdev, "-device", device)
	}

	// Kernel arguments
	kernelArgs := p.buildKernelArgs(options)
	if kernelArgs != "" {
		args = append(args, "-append", kernelArgs)
	}

	// Huge pages
	if hugePages {
		args = append(args, "-mem-prealloc", "-mem-path", "/dev/hugepages")
	}

	return args
}

// buildKernelArgs builds the kernel command line
func (p *Process) buildKernelArgs(options ProcessOptions) string {
	args := []string{
		"console=ttyS0",
		"root=/dev/vda",
		"rw",
		"panic=1",
		"reboot=k",
	}

	// Init script
	if options.InitScriptPath != "" {
		args = append(args, fmt.Sprintf("init=%s", options.InitScriptPath))
	}

	// Network configuration
	if p.slot != nil {
		ipConfig := fmt.Sprintf("ip=%s::%s:%s:instance:%s:off",
			p.slot.NamespaceIP(),
			p.slot.TapIPString(),
			p.slot.TapMaskString(),
			p.slot.VpeerName(),
		)
		args = append(args, ipConfig)
	}

	// Quiet mode
	if !options.KernelLogs && !options.SystemdToKernelLogs {
		args = append(args, "quiet", "loglevel=1")
	} else {
		args = append(args, "loglevel=5")
	}

	// Systemd logs
	if options.SystemdToKernelLogs {
		args = append(args, "systemd.journald.forward_to_console")
	}

	// KVM clock
	if options.KvmClock {
		args = append(args, "clocksource=kvm-clock")
	}

	return strings.Join(args, " ")
}

// getMachineType returns the appropriate machine type for the platform
func (p *Process) getMachineType() string {
	// Use microvm for Linux (similar to Firecracker), q35 for others
	if runtime.GOOS == "linux" {
		return "microvm,x-option-roms=off,rtc=off"
	}
	return "q35"
}

// getAccelType returns the appropriate acceleration type
func (p *Process) getAccelType() string {
	switch runtime.GOOS {
	case "linux":
		// Check if KVM is available
		if _, err := os.Stat("/dev/kvm"); err == nil {
			return "kvm"
		}
		return "tcg"
	case "darwin":
		return "hvf"
	case "windows":
		return "whpx"
	default:
		return "tcg"
	}
}

// configure starts the QEMU process
func (p *Process) configure(
	ctx context.Context,
	sbxMetadata sbxlogger.LoggerMetadata,
	stdoutExternal io.Writer,
	stderrExternal io.Writer,
) error {
	ctx, childSpan := tracer.Start(ctx, "configure-qemu")
	defer childSpan.End()

	stdoutWriter := &zapio.Writer{Log: sbxlogger.I(sbxMetadata).Logger.Detach(ctx), Level: zap.InfoLevel}
	stdoutWriters := []io.Writer{stdoutWriter}
	if stdoutExternal != nil {
		stdoutWriters = append(stdoutWriters, stdoutExternal)
	}
	p.cmd.Stdout = io.MultiWriter(stdoutWriters...)

	stderrWriter := &zapio.Writer{Log: sbxlogger.I(sbxMetadata).Logger.Detach(ctx), Level: zap.ErrorLevel}
	stderrWriters := []io.Writer{stderrWriter}
	if stderrExternal != nil {
		stderrWriters = append(stderrWriters, stderrExternal)
	}
	p.cmd.Stderr = io.MultiWriter(stderrWriters...)

	err := p.cmd.Start()
	if err != nil {
		return fmt.Errorf("error starting QEMU process: %w", err)
	}

	startCtx, cancelStart := context.WithCancelCause(ctx)
	defer cancelStart(fmt.Errorf("QEMU finished starting"))

	go func() {
		defer stderrWriter.Close()
		defer stdoutWriter.Close()

		waitErr := p.cmd.Wait()
		if waitErr != nil {
			var exitErr *exec.ExitError
			if errors.As(waitErr, &exitErr) {
				if status, ok := exitErr.Sys().(syscall.WaitStatus); ok && status.Signaled() {
					if status.Signal() == syscall.SIGKILL || status.Signal() == syscall.SIGTERM {
						p.Exit.SetError(nil)
						return
					}
				}
			}

			logger.L().Error(ctx, "error waiting for QEMU process", zap.Error(waitErr))
			errMsg := fmt.Errorf("error waiting for QEMU process: %w", waitErr)
			p.Exit.SetError(errMsg)
			cancelStart(errMsg)
			return
		}

		p.Exit.SetError(nil)
	}()

	// Wait for QMP socket to be available
	err = socket.Wait(startCtx, p.qmpSocketPath)
	if err != nil {
		errMsg := fmt.Errorf("error waiting for QMP socket: %w", err)
		qemuStopErr := p.Stop(ctx)
		return errors.Join(errMsg, qemuStopErr)
	}

	return nil
}

// Create starts a new QEMU VM
func (p *Process) Create(
	ctx context.Context,
	sbxMetadata sbxlogger.LoggerMetadata,
	vCPUCount int64,
	memoryMB int64,
	hugePages bool,
	options ProcessOptions,
) error {
	ctx, childSpan := tracer.Start(ctx, "create-qemu")
	defer childSpan.End()

	// Set rootfs path
	p.rootfsPath = p.providerRootfsPath

	// Build QEMU arguments
	args := p.buildArgs(vCPUCount, memoryMB, hugePages, options)

	qemuPath, err := exec.LookPath(QEMUBinaryName)
	if err != nil {
		return fmt.Errorf("QEMU binary not found: %w", err)
	}

	p.cmd = exec.CommandContext(ctx, qemuPath, args...)

	telemetry.SetAttributes(ctx,
		attribute.String("sandbox.qemu.args", strings.Join(args, " ")),
	)

	err = p.configure(ctx, sbxMetadata, options.Stdout, options.Stderr)
	if err != nil {
		qemuStopErr := p.Stop(ctx)
		return errors.Join(fmt.Errorf("error configuring QEMU: %w", err), qemuStopErr)
	}

	telemetry.ReportEvent(ctx, "started QEMU")

	return nil
}

// Resume restores a VM from a snapshot
func (p *Process) Resume(
	ctx context.Context,
	sbxMetadata sbxlogger.SandboxMetadata,
	uffdSocketPath string,
	snapfile template.File,
	uffdReady chan struct{},
	slot *network.Slot,
) error {
	ctx, span := tracer.Start(ctx, "resume-qemu")
	defer span.End()

	// QEMU snapshot loading is different from Firecracker
	// We need to start QEMU and then load the snapshot via QMP

	// For now, return an error indicating snapshot support is limited
	// Full implementation would require:
	// 1. Start QEMU with -incoming defer
	// 2. Load memory and device state via QMP
	// 3. Resume VM

	return fmt.Errorf("QEMU snapshot resume not yet fully implemented - use Create for development")
}

// Pid returns the process ID
func (p *Process) Pid() (int, error) {
	if p.cmd == nil || p.cmd.Process == nil {
		return 0, fmt.Errorf("QEMU process not started")
	}
	return p.cmd.Process.Pid, nil
}

// Stop terminates the QEMU process
func (p *Process) Stop(ctx context.Context) error {
	if p.cmd == nil || p.cmd.Process == nil {
		return fmt.Errorf("QEMU process not started")
	}

	if hasProcessExited(p.cmd) {
		logger.L().Info(ctx, "QEMU process already exited", logger.WithSandboxID(p.files.SandboxID))
		return nil
	}

	ctx = context.WithoutCancel(ctx)

	// Try graceful shutdown via QMP first
	if p.client != nil {
		if err := p.client.Quit(ctx); err != nil {
			logger.L().Warn(ctx, "failed to send QMP quit command", zap.Error(err))
		}
	}

	// Send SIGTERM
	err := p.cmd.Process.Signal(syscall.SIGTERM)
	if err != nil {
		if errors.Is(err, os.ErrProcessDone) {
			return nil
		}
		logger.L().Warn(ctx, "failed to send SIGTERM to QEMU", zap.Error(err))
	}

	// Force kill after timeout
	go func() {
		select {
		case <-time.After(10 * time.Second):
			if err := p.cmd.Process.Kill(); err != nil {
				logger.L().Warn(ctx, "failed to send SIGKILL to QEMU", zap.Error(err))
			}
		case <-p.Exit.Done():
			return
		}
	}()

	return nil
}

// Pause pauses the VM via QMP
func (p *Process) Pause(ctx context.Context) error {
	ctx, childSpan := tracer.Start(ctx, "pause-qemu")
	defer childSpan.End()

	return p.client.Stop(ctx)
}

// CreateSnapshot creates a VM snapshot
func (p *Process) CreateSnapshot(ctx context.Context, snapfilePath, memfilePath string) error {
	ctx, childSpan := tracer.Start(ctx, "create-snapshot-qemu")
	defer childSpan.End()

	// Pause VM first
	if err := p.Pause(ctx); err != nil {
		return fmt.Errorf("failed to pause VM before snapshot: %w", err)
	}

	// Save VM state via QMP
	return p.client.SaveSnapshot(ctx, snapfilePath, memfilePath)
}

func hasProcessExited(cmd *exec.Cmd) bool {
	return cmd == nil || cmd.ProcessState != nil
}
