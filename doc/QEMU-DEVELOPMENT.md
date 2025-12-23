# QEMU Development Guide for Windows/macOS

This guide explains how to use QEMU as an alternative VM backend for local development on Windows and macOS, since Firecracker only supports Linux.

## Overview

The E2B Infrastructure now supports two VM providers:

| Provider | Platforms | Use Case |
|----------|-----------|----------|
| **Firecracker** | Linux only | Production, high-performance |
| **QEMU** | Windows, macOS, Linux | Development, cross-platform |

## Configuration

### Environment Variable

Set the `E2B_VM_PROVIDER` environment variable to select the VM provider:

```bash
# Use QEMU (recommended for Windows/macOS development)
export E2B_VM_PROVIDER=qemu

# Use Firecracker (default, Linux only)
export E2B_VM_PROVIDER=firecracker
```

### Automatic Selection

If `E2B_VM_PROVIDER` is not set:
- **Linux**: Uses Firecracker (default)
- **Windows/macOS**: Automatically uses QEMU

## Prerequisites

### Windows

1. **Install QEMU**:
   ```powershell
   # Using Chocolatey
   choco install qemu
   
   # Or download from https://qemu.weilnetz.de/w64/
   ```

2. **Enable Windows Hypervisor Platform (WHPX)** for hardware acceleration:
   - Open "Turn Windows features on or off"
   - Enable "Windows Hypervisor Platform"
   - Restart your computer

3. **Verify installation**:
   ```powershell
   qemu-system-x86_64 --version
   ```

### macOS

1. **Install QEMU**:
   ```bash
   brew install qemu
   ```

2. **Hypervisor.framework** is automatically available on macOS 10.10+

3. **Verify installation**:
   ```bash
   qemu-system-x86_64 --version
   ```

### Linux

1. **Install QEMU** (optional, Firecracker is preferred):
   ```bash
   # Ubuntu/Debian
   sudo apt-get install qemu-system-x86
   
   # Fedora/RHEL
   sudo dnf install qemu-system-x86
   ```

2. **Ensure KVM access**:
   ```bash
   sudo usermod -aG kvm $USER
   ```

## Hardware Acceleration

The QEMU implementation automatically selects the best available accelerator:

| Platform | Accelerator | Performance |
|----------|-------------|-------------|
| Linux | KVM | Near-native |
| macOS | HVF (Hypervisor.framework) | Good |
| Windows | WHPX (Windows Hypervisor Platform) | Good |
| Fallback | TCG (software emulation) | Slow |

## Usage

### Running the Orchestrator

```bash
# On Windows/macOS, set the provider
export E2B_VM_PROVIDER=qemu

# Start the orchestrator
make -C packages/orchestrator run
```

### Checking Provider Status

The orchestrator logs which VM provider is being used:

```
INFO: Created QEMU VM process  sandbox_id=xyz  os=windows
```

or

```
INFO: Created Firecracker VM process  sandbox_id=xyz
```

## Limitations

### QEMU vs Firecracker

| Feature | Firecracker | QEMU |
|---------|-------------|------|
| Boot time | ~125ms | ~500ms-1s |
| Memory overhead | Minimal | Higher |
| Snapshot support | Full | Limited |
| Security isolation | Strong (microVM) | Standard |
| Platform support | Linux only | Cross-platform |

### Known QEMU Limitations

1. **Snapshots**: QEMU snapshot/resume is experimental and may not work for all use cases
2. **Performance**: Slower boot times compared to Firecracker
3. **Memory**: Higher memory overhead per VM
4. **NBD**: Network Block Device support may require additional setup

## Troubleshooting

### QEMU Binary Not Found

```
Error: QEMU binary not found: exec: "qemu-system-x86_64": executable file not found in $PATH
```

**Solution**: Ensure QEMU is installed and in your PATH.

### No Hardware Acceleration

```
Warning: TCG accelerator not available, falling back to software emulation
```

**Solution**: 
- Windows: Enable WHPX in Windows Features
- macOS: Ensure you're running macOS 10.10+
- Linux: Install and configure KVM

### Kernel Not Found

```
Error: kernel file not found at /path/to/kernel
```

**Solution**: Ensure the kernel files are properly set up in the configured directory.

### Permission Denied on Socket

```
Error: failed to connect to QMP socket: permission denied
```

**Solution**: Check file permissions on the socket directory.

## Architecture

The QEMU integration is implemented through the VM provider abstraction:

```
packages/orchestrator/internal/sandbox/
├── vm_process.go         # VMProcess interface and factory
├── qemu/
│   ├── config.go         # QEMU configuration constants
│   ├── process.go        # QEMU process management
│   ├── client.go         # QMP protocol client
│   └── qemu_test.go      # Unit tests
└── fc/
    └── process.go        # Existing Firecracker implementation
```

### VMProcess Interface

Both Firecracker and QEMU implement the `VMProcess` interface:

```go
type VMProcess interface {
    Create(ctx, metadata, vCPU, memMB, hugePages, options) error
    Resume(ctx, metadata, uffdPath, snapfile, uffdReady, slot) error
    Stop(ctx) error
    Pause(ctx) error
    CreateSnapshot(ctx, snapPath, memPath) error
    Pid() (int, error)
    GetExit() *utils.ErrorOnce
    GetVersions() fc.FirecrackerVersions
}
```

## Contributing

When modifying VM-related code:

1. Ensure changes work with both Firecracker and QEMU
2. Test on at least two platforms (Linux + Windows or macOS)
3. Update this documentation if adding new features
4. Add appropriate platform-specific build tags if needed
