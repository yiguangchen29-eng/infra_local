package qemu

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersions_QEMUPath(t *testing.T) {
	versions := Versions{
		KernelVersion: "5.10.186",
		QEMUVersion:   "8.0.0",
	}

	path := versions.QEMUPath()
	assert.Equal(t, QEMUBinaryName, path)
}

func TestVersions_SandboxKernelDir(t *testing.T) {
	versions := Versions{
		KernelVersion: "5.10.186",
		QEMUVersion:   "8.0.0",
	}

	dir := versions.SandboxKernelDir()
	assert.Equal(t, "5.10.186", dir)
}

func TestConfig_SocketPaths(t *testing.T) {
	cfg := &Config{
		SocketDir: "/tmp/sandbox-123",
	}

	assert.Equal(t, "/tmp/sandbox-123/qmp.sock", cfg.QMPSocketPath())
	assert.Equal(t, "/tmp/sandbox-123/serial.sock", cfg.SerialSocketPath())
	assert.Equal(t, "/tmp/sandbox-123/monitor.sock", cfg.MonitorSocketPath())
}

func TestProcess_GetMachineType(t *testing.T) {
	p := &Process{}
	machineType := p.getMachineType()

	if runtime.GOOS == "linux" {
		assert.Contains(t, machineType, "microvm")
	} else {
		assert.Equal(t, "q35", machineType)
	}
}

func TestProcess_GetAccelType(t *testing.T) {
	p := &Process{}
	accel := p.getAccelType()

	switch runtime.GOOS {
	case "linux":
		// Could be kvm or tcg depending on /dev/kvm availability
		assert.Contains(t, []string{"kvm", "tcg"}, accel)
	case "darwin":
		assert.Equal(t, "hvf", accel)
	case "windows":
		assert.Equal(t, "whpx", accel)
	default:
		assert.Equal(t, "tcg", accel)
	}
}

func TestProcess_BuildKernelArgs(t *testing.T) {
	p := &Process{}

	options := ProcessOptions{
		InitScriptPath:      "/sbin/init",
		KernelLogs:          false,
		SystemdToKernelLogs: false,
		KvmClock:            true,
	}

	args := p.buildKernelArgs(options)

	assert.Contains(t, args, "console=ttyS0")
	assert.Contains(t, args, "root=/dev/vda")
	assert.Contains(t, args, "init=/sbin/init")
	assert.Contains(t, args, "clocksource=kvm-clock")
	assert.Contains(t, args, "quiet")
}

func TestProcess_BuildKernelArgs_WithLogs(t *testing.T) {
	p := &Process{}

	options := ProcessOptions{
		KernelLogs: true,
	}

	args := p.buildKernelArgs(options)

	assert.Contains(t, args, "loglevel=5")
	assert.NotContains(t, args, "quiet")
}

func TestIsQEMUAvailable(t *testing.T) {
	// This test checks if the QEMU detection works
	_, err := exec.LookPath(QEMUBinaryName)
	if err != nil {
		t.Skip("QEMU not installed, skipping availability test")
	}

	// If we get here, QEMU should be available
	assert.NotEmpty(t, QEMUBinaryName)
}

func TestClient_NewClient(t *testing.T) {
	client := NewClient("/tmp/test-qmp.sock")
	assert.NotNil(t, client)
	assert.Equal(t, "/tmp/test-qmp.sock", client.socketPath)
	assert.False(t, client.connected)
}

func TestQMPCommand_JSON(t *testing.T) {
	cmd := qmpCommand{
		Execute: "query-status",
	}

	// Just verify the struct is correctly defined
	assert.Equal(t, "query-status", cmd.Execute)
	assert.Nil(t, cmd.Arguments)
}

func TestQMPCommand_WithArgs(t *testing.T) {
	cmd := qmpCommand{
		Execute: "migrate",
		Arguments: map[string]string{
			"uri": "exec:cat > /tmp/snapshot",
		},
	}

	assert.Equal(t, "migrate", cmd.Execute)
	assert.NotNil(t, cmd.Arguments)
}

// Integration test - requires QEMU to be running
func TestClient_Connect_NoSocket(t *testing.T) {
	client := NewClient("/tmp/nonexistent-socket.sock")

	ctx := context.Background()
	err := client.Connect(ctx)

	// Should fail because socket doesn't exist
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "connect")
}

func TestProvider_IsSupported(t *testing.T) {
	// Skip if QEMU is not installed
	if _, err := exec.LookPath(QEMUBinaryName); err != nil {
		t.Skip("QEMU not installed")
	}

	// Create a minimal config for testing
	p := &Provider{}
	assert.True(t, p.IsSupported())
}

func TestProvider_GetAccelerator(t *testing.T) {
	p := &Provider{}
	accel := p.GetAccelerator()

	// Should return a valid accelerator type
	validTypes := []AccelType{AccelKVM, AccelHVF, AccelWHPX, AccelTCG}
	assert.Contains(t, validTypes, accel)
}

// Benchmark for kernel args building
func BenchmarkBuildKernelArgs(b *testing.B) {
	p := &Process{}
	options := ProcessOptions{
		InitScriptPath:      "/sbin/init",
		KernelLogs:          true,
		SystemdToKernelLogs: true,
		KvmClock:            true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = p.buildKernelArgs(options)
	}
}

// Helper to skip tests on non-Linux systems
func skipIfNotLinux(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Skipping test on non-Linux system")
	}
}

// Helper to check if running in CI
func isCI() bool {
	return os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != ""
}
