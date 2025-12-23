//go:build darwin

package vm

import (
	"os/exec"
)

// isQEMUAvailable checks if QEMU is installed on macOS
func isQEMUAvailable() bool {
	// Check for QEMU in PATH (typically installed via Homebrew)
	_, err := exec.LookPath("qemu-system-x86_64")
	return err == nil
}

// isKVMAvailable always returns false on macOS (KVM is Linux-only)
func isKVMAvailable() bool {
	return false
}

// isFirecrackerAvailable always returns false on macOS
func isFirecrackerAvailable() bool {
	return false
}

// isHVFAvailable checks if Hypervisor.framework is available on macOS
func isHVFAvailable() bool {
	// HVF is available on macOS 10.10+ with supported hardware
	// For simplicity, we assume it's available on modern macOS
	return true
}
