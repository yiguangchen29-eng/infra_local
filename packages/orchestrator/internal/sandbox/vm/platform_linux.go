//go:build linux

package vm

import (
	"os"
	"os/exec"
)

// isQEMUAvailable checks if QEMU is installed on Linux
func isQEMUAvailable() bool {
	_, err := exec.LookPath("qemu-system-x86_64")
	return err == nil
}

// isKVMAvailable checks if KVM is available on Linux
func isKVMAvailable() bool {
	_, err := os.Stat("/dev/kvm")
	return err == nil
}

// isFirecrackerAvailable checks if Firecracker can run on this system
func isFirecrackerAvailable() bool {
	// Firecracker requires Linux and KVM
	return isKVMAvailable()
}
