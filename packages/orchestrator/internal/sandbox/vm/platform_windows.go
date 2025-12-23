//go:build windows

package vm

import (
	"os/exec"
)

// isQEMUAvailable checks if QEMU is installed on Windows
func isQEMUAvailable() bool {
	// Check common QEMU paths on Windows
	paths := []string{
		"qemu-system-x86_64.exe",
		"C:\\Program Files\\qemu\\qemu-system-x86_64.exe",
		"C:\\Program Files (x86)\\qemu\\qemu-system-x86_64.exe",
	}

	for _, path := range paths {
		if _, err := exec.LookPath(path); err == nil {
			return true
		}
	}

	return false
}

// isKVMAvailable always returns false on Windows (KVM is Linux-only)
func isKVMAvailable() bool {
	return false
}

// isFirecrackerAvailable always returns false on Windows
func isFirecrackerAvailable() bool {
	return false
}

// isWHPXAvailable checks if Windows Hypervisor Platform is available
func isWHPXAvailable() bool {
	// Check if WHPX is enabled
	// This is a simplified check - full implementation would query Windows features
	return false
}
