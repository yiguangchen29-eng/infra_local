# QEMU VM Provider

This package provides QEMU as an alternative VM backend for E2B, enabling development on non-Linux platforms (Windows, macOS).

## Overview

Firecracker, the default VM technology used by E2B, only runs on Linux with KVM support. For developers on Windows or macOS, QEMU provides a cross-platform alternative that enables local development and testing.

## Quick Start

### Prerequisites

**Windows (WSL2 recommended):**
```powershell
# Option 1: Use WSL2 (recommended)
wsl --install -d Ubuntu-22.04
wsl
sudo apt install qemu-system-x86

# Option 2: Native Windows QEMU
# Download from: https://www.qemu.org/download/#windows
```

**macOS:**
```bash
brew install qemu
```

**Linux:**
```bash
# Debian/Ubuntu
sudo apt install qemu-system-x86 qemu-utils

# RHEL/CentOS
sudo yum install qemu-kvm
```

### Configuration

Set the environment variable to use QEMU:

```bash
export E2B_VM_PROVIDER=qemu
```

Or in your `.env` file:
```
E2B_VM_PROVIDER=qemu
```

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                     Sandbox Factory                          │
├─────────────────────────────────────────────────────────────┤
│                     VM Provider Interface                    │
├─────────────────┬───────────────────────────────────────────┤
│   Firecracker   │              QEMU                          │
│   (Linux/KVM)   │     (Windows/macOS/Linux)                  │
├─────────────────┼───────────────────────────────────────────┤
│  fc/process.go  │     qemu/process.go                        │
│  fc/client.go   │     qemu/client.go (QMP)                   │
└─────────────────┴───────────────────────────────────────────┘
```

## Files

- `vm/provider.go` - Interface definitions and types
- `vm/factory.go` - Factory for creating VM providers
- `vm/selector.go` - Provider selection logic
- `vm/platform_*.go` - Platform-specific availability checks
- `qemu/config.go` - QEMU configuration and constants
- `qemu/process.go` - QEMU process management
- `qemu/client.go` - QMP (QEMU Machine Protocol) client
- `qemu/provider.go` - QEMU provider implementation

## QMP (QEMU Machine Protocol)

QEMU is controlled via QMP, a JSON-based protocol over Unix sockets. The client supports:

- `stop` - Pause VM
- `cont` - Resume VM
- `quit` - Terminate QEMU
- `query-status` - Get VM status
- `migrate` - Save VM state (snapshot)
- `migrate-incoming` - Load VM state

## Feature Comparison

| Feature | Firecracker | QEMU (KVM) | QEMU (TCG) |
|---------|-------------|------------|------------|
| Startup time | ~125ms | ~1s | ~3-5s |
| Memory overhead | ~5MB | ~30MB | ~50MB |
| CPU performance | Native | Near-native | 50-70% |
| Snapshot support | Full | Limited | Limited |
| Platform | Linux only | Cross-platform | Cross-platform |
| Production use | ✅ | ⚠️ Dev only | ⚠️ Dev only |

## Limitations

1. **Snapshot/Resume**: QEMU snapshot support is not fully compatible with Firecracker's snapshot format. For development, use fresh VM creation instead of resume.

2. **Performance**: QEMU is slower than Firecracker, especially without hardware acceleration (TCG mode).

3. **Production**: QEMU mode is intended for development only. Production deployments should use Firecracker on Linux.

## Troubleshooting

### QEMU not found
```
Error: QEMU binary not found
```
Solution: Install QEMU and ensure `qemu-system-x86_64` is in your PATH.

### KVM not available
```
Warning: No hardware acceleration available, using TCG
```
Solution: 
- Linux: Check if `/dev/kvm` exists and is accessible
- Windows WSL2: Update to Windows 11 with WSL2 5.15+ kernel
- macOS: HVF should be automatic on supported hardware

### Permission denied on /dev/kvm
```
Error: Could not access KVM kernel module
```
Solution:
```bash
sudo chmod 666 /dev/kvm
# Or add user to kvm group
sudo usermod -aG kvm $USER
```

## Development

### Running tests
```bash
cd packages/orchestrator
go test -v ./internal/sandbox/qemu/...
```

### Adding new QMP commands

1. Add method to `qemu/client.go`
2. Follow the pattern of existing commands (Stop, Cont, etc.)
3. Add tests in `qemu/qemu_test.go`

## References

- [QEMU Documentation](https://www.qemu.org/docs/master/)
- [QMP Protocol](https://wiki.qemu.org/Documentation/QMP)
- [Firecracker](https://firecracker-microvm.github.io/)
