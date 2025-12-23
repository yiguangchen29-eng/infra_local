// Package vm provides VM provider abstraction and selection
package vm

import (
	"fmt"
	"runtime"
)

// PlatformInfo contains information about the current platform
type PlatformInfo struct {
	OS               string
	Arch             string
	FirecrackerOK    bool
	QEMUAvailable    bool
	KVMAvailable     bool
	RecommendedVM    ProviderType
	AccelerationType string
}

// GetPlatformInfo returns information about the current platform
func GetPlatformInfo() PlatformInfo {
	info := PlatformInfo{
		OS:            runtime.GOOS,
		Arch:          runtime.GOARCH,
		FirecrackerOK: runtime.GOOS == "linux",
	}

	// Check QEMU availability
	info.QEMUAvailable = isQEMUAvailable()

	// Check KVM availability (Linux only)
	if runtime.GOOS == "linux" {
		info.KVMAvailable = isKVMAvailable()
	}

	// Determine recommended VM provider
	if info.FirecrackerOK {
		info.RecommendedVM = ProviderFirecracker
		info.AccelerationType = "kvm"
	} else if info.QEMUAvailable {
		info.RecommendedVM = ProviderQEMU
		switch runtime.GOOS {
		case "darwin":
			info.AccelerationType = "hvf"
		case "windows":
			info.AccelerationType = "whpx"
		default:
			info.AccelerationType = "tcg"
		}
	} else {
		info.RecommendedVM = ProviderFirecracker // Default, will fail on non-Linux
		info.AccelerationType = "none"
	}

	return info
}

// ValidateProvider checks if the requested provider is valid for this platform
func ValidateProvider(provider ProviderType) error {
	info := GetPlatformInfo()

	switch provider {
	case ProviderFirecracker:
		if !info.FirecrackerOK {
			return fmt.Errorf(
				"Firecracker is not supported on %s/%s. "+
					"Please use E2B_VM_PROVIDER=qemu for development on this platform, "+
					"or use a Linux system for production",
				info.OS, info.Arch,
			)
		}
		return nil

	case ProviderQEMU:
		if !info.QEMUAvailable {
			return fmt.Errorf(
				"QEMU is not available. Please install QEMU:\n"+
					"  - Windows: https://www.qemu.org/download/#windows\n"+
					"  - macOS: brew install qemu\n"+
					"  - Linux: apt install qemu-system-x86 or yum install qemu-kvm",
			)
		}
		return nil

	default:
		return fmt.Errorf("unknown VM provider: %s. Supported: firecracker, qemu", provider)
	}
}

// PrintPlatformInfo prints platform information for debugging
func PrintPlatformInfo() {
	info := GetPlatformInfo()

	fmt.Printf("Platform Information:\n")
	fmt.Printf("  OS:               %s\n", info.OS)
	fmt.Printf("  Architecture:     %s\n", info.Arch)
	fmt.Printf("  Firecracker:      %v\n", boolToStatus(info.FirecrackerOK))
	fmt.Printf("  QEMU Available:   %v\n", boolToStatus(info.QEMUAvailable))
	fmt.Printf("  KVM Available:    %v\n", boolToStatus(info.KVMAvailable))
	fmt.Printf("  Recommended VM:   %s\n", info.RecommendedVM)
	fmt.Printf("  Acceleration:     %s\n", info.AccelerationType)
}

func boolToStatus(b bool) string {
	if b {
		return "✓ available"
	}
	return "✗ not available"
}
