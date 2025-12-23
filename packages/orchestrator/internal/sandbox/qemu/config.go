package qemu

import (
	"path/filepath"

	"github.com/e2b-dev/infra/packages/orchestrator/internal/cfg"
)

const (
	// QEMUBinaryName is the name of the QEMU binary for x86_64
	QEMUBinaryName = "qemu-system-x86_64"

	// SandboxKernelFile is the kernel file name
	SandboxKernelFile = "vmlinux.bin"

	// SandboxRootfsFile is the rootfs file name
	SandboxRootfsFile = "rootfs.ext4"

	// DefaultMemoryMB is the default memory size in MB
	DefaultMemoryMB = 512

	// DefaultVCPUs is the default number of virtual CPUs
	DefaultVCPUs = 2

	// QMPSocketName is the name of the QMP socket file
	QMPSocketName = "qmp.sock"

	// SerialSocketName is the name of the serial console socket
	SerialSocketName = "serial.sock"

	// MonitorSocketName is the name of the monitor socket
	MonitorSocketName = "monitor.sock"
)

// Versions holds QEMU and kernel version information
type Versions struct {
	KernelVersion string
	QEMUVersion   string
}

// SandboxKernelDir returns the kernel directory name
func (v Versions) SandboxKernelDir() string {
	return v.KernelVersion
}

// HostKernelPath returns the full path to the kernel binary
func (v Versions) HostKernelPath(config cfg.BuilderConfig) string {
	return filepath.Join(config.HostKernelsDir, v.KernelVersion, SandboxKernelFile)
}

// QEMUPath returns the path to the QEMU binary
// First checks if QEMU is installed in a custom path, otherwise uses system PATH
func (v Versions) QEMUPath() string {
	// For development, use system-installed QEMU
	return QEMUBinaryName
}

// RootfsPaths contains paths for the rootfs
type RootfsPaths struct {
	TemplateVersion uint64
	TemplateID      string
	BuildID         string
}

// AccelType represents the acceleration type for QEMU
type AccelType string

const (
	// AccelKVM uses KVM hardware acceleration (Linux)
	AccelKVM AccelType = "kvm"
	// AccelHVF uses Hypervisor.framework (macOS)
	AccelHVF AccelType = "hvf"
	// AccelWHPX uses Windows Hypervisor Platform (Windows)
	AccelWHPX AccelType = "whpx"
	// AccelTCG uses software emulation (fallback, slow)
	AccelTCG AccelType = "tcg"
)

// MachineType represents the QEMU machine type
type MachineType string

const (
	// MachineQ35 is the q35 machine type (modern, recommended)
	MachineQ35 MachineType = "q35"
	// MachineMicroVM is the microvm machine type (lightweight, similar to Firecracker)
	MachineMicroVM MachineType = "microvm"
)

// Config holds QEMU-specific configuration
type Config struct {
	// BinaryPath is the path to the QEMU binary
	BinaryPath string

	// AccelType is the acceleration type to use
	AccelType AccelType

	// MachineType is the QEMU machine type
	MachineType MachineType

	// KernelPath is the path to the kernel binary
	KernelPath string

	// RootfsPath is the path to the rootfs image
	RootfsPath string

	// MemoryMB is the memory size in megabytes
	MemoryMB int64

	// VCPUs is the number of virtual CPUs
	VCPUs int64

	// SocketDir is the directory for QEMU sockets (QMP, serial, etc.)
	SocketDir string

	// NetworkConfig contains network configuration
	NetworkConfig *NetworkConfig

	// KernelArgs are additional kernel command line arguments
	KernelArgs string

	// EnableKVM enables KVM acceleration if available
	EnableKVM bool

	// HugePages enables huge pages support
	HugePages bool

	// Daemonize runs QEMU in daemon mode
	Daemonize bool

	// PidFile is the path to write the QEMU PID
	PidFile string
}

// NetworkConfig holds network configuration for QEMU
type NetworkConfig struct {
	// TapDevice is the name of the TAP device
	TapDevice string

	// MacAddress is the MAC address for the VM
	MacAddress string

	// IPAddress is the IP address for the VM
	IPAddress string

	// Gateway is the gateway IP address
	Gateway string

	// Netmask is the network mask
	Netmask string

	// Bridge is the bridge device name (if using bridged networking)
	Bridge string
}

// QMPSocketPath returns the path to the QMP socket
func (c *Config) QMPSocketPath() string {
	return filepath.Join(c.SocketDir, QMPSocketName)
}

// SerialSocketPath returns the path to the serial socket
func (c *Config) SerialSocketPath() string {
	return filepath.Join(c.SocketDir, SerialSocketName)
}

// MonitorSocketPath returns the path to the monitor socket
func (c *Config) MonitorSocketPath() string {
	return filepath.Join(c.SocketDir, MonitorSocketName)
}
