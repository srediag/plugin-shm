# Plugin-SHM

**plugin-shm** is a high-performance shared memory plugin runtime that combines the ultra-low latency communication capabilities of `shmipc-go` with a secure, observable, and extensible plugin architecture. This project provides enterprise-grade plugin management with zero-copy IPC, making it ideal for performance-critical applications.

## Key Features

### Core Performance

- **Zero-copy shared memory communication** between host and plugins (inherited from shmipc-go)
- **Batch I/O operations** for optimized system call reduction
- **Lock-free ring buffer** implementation for minimal contention
- **Proven performance scaling** from 64B to 4MB messages
- **Parallel ping-pong benchmarking** for accurate performance measurement

### Plugin Management

- **Hot-reload support** with zero downtime
- **Secure plugin loading** with SHA256 + cosign signature validation
- **Plugin lifecycle management** with health monitoring
- **Governance and audit logging** for all plugin operations

### Architecture

- **Multi-transport support** (shared memory, TCP fallback)
- **Cross-platform compatibility** (Linux primary, MacOS/Windows planned)
- **Modular design** for easy extension
- **Clean API separation** between transport and plugin layers

## Performance Benchmarks

### Benchmark Capabilities

The system includes comprehensive benchmarking tools that test:

- **Parallel Ping-Pong Tests**: Both SHMIPC and Unix Domain Socket (UDS) implementations
- **Message Size Range**: From 64B to 4MB to cover various use cases
- **Memory Efficiency**: Configurable queue capacities and buffer sizes
- **Real-world Scenarios**: Tests include parallel operations and stream management

### Benchmark Configuration

Default benchmark settings:

- Queue Capacity: 65,535 entries
- Write Timeout: 1 second
- Shared Memory Buffer: 256MB (512MB for messages ≥4MB)
- Memory Mapping: Uses memfd for optimal performance
- Buffer Slice Distribution:
  - 70% optimized for likely message size
  - 20% for 16KB messages
  - 10% for 64KB messages

### Available Benchmark Tests

#### SHMIPC Tests

- BenchmarkParallelPingPongByShmipc64B
- BenchmarkParallelPingPongByShmipc512B
- BenchmarkParallelPingPongByShmipc1KB
- BenchmarkParallelPingPongByShmipc4KB
- BenchmarkParallelPingPongByShmipc16KB
- BenchmarkParallelPingPongByShmipc32KB
- BenchmarkParallelPingPongByShmipc64KB
- BenchmarkParallelPingPongByShmipc256KB
- BenchmarkParallelPingPongByShmipc512KB
- BenchmarkParallelPingPongByShmipc1MB
- BenchmarkParallelPingPongByShmipc4MB

#### Unix Domain Socket Tests

- BenchmarkParallelPingPongByUds64B
- BenchmarkParallelPingPongByUds512B
- BenchmarkParallelPingPongByUds1KB
- BenchmarkParallelPingPongByUds4KB
- BenchmarkParallelPingPongByUds16KB
- BenchmarkParallelPingPongByUds64KB
- BenchmarkParallelPingPongByUds256KB
- BenchmarkParallelPingPongByUds512KB
- BenchmarkParallelPingPongByUds1MB
- BenchmarkParallelPingPongByUds4MB

*For detailed benchmark results and methodology, see [BENCHMARKS.md](docs/BENCHMARKS.md)*

## Quick Start

### Installation

```bash
go get github.com/srediag/plugin-shm
```

### Basic Usage

```go
import "github.com/srediag/plugin-shm/pkg/shmipc-go"

// Initialize plugin runtime
runtime, err := pluginshm.NewRuntime(pluginshm.Config{
    PluginDir: "./plugins",
    Security: pluginshm.SecurityConfig{
        EnableSignatureValidation: true,
    },
})

// Load a plugin
plugin, err := runtime.LoadPlugin("my-plugin")

// Use zero-copy IPC
result, err := plugin.Call("method", data)
```

## Architecture Overview

Plugin-SHM uses a layered architecture:

1. **Transport Layer** - Zero-copy shared memory communication
2. **Plugin Runtime** - Lifecycle management and security
3. **Governance Layer** - Monitoring, metrics, and audit logging

## Migration from Legacy

For users migrating from the legacy plugin system:

1. Replace direct IPC calls with Plugin-SHM's high-level API
2. Update plugin manifests to include security metadata
3. Implement new lifecycle hooks if needed

See [MIGRATION.md](docs/MIGRATION.md) for detailed steps.

## Roadmap

See [ROADMAP.md](ROADMAP.md) for detailed development plans including:

- Enhanced security features
- Multi-platform support
- Distributed plugin support
- Advanced monitoring capabilities

## Contributing

We welcome contributions! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

Plugin-SHM is licensed under Apache 2.0. This project builds upon:

- [`shmipc-go`](https://github.com/cloudwego/shmipc-go) - High-performance shared memory IPC
- Original Plugin-SHM architecture for plugin management

## Security

For security concerns, please see [SECURITY.md](docs/SECURITY.md)
