# Plugin-SHM Core Packages

This directory contains the core packages of the Plugin-SHM system, built on top of the high-performance `shmipc-go` transport layer.

## Package Structure

### Core Components

- **`shmipc-go/`**: High-performance shared memory transport (unmodified from original)
- **`lifecycle/`**: Plugin lifecycle management and hot reload
- **`security/`**: Plugin validation, signing, and permissions
- **`memory/`**: Memory management and isolation
- **`transport/`**: Transport abstraction layer
- **`audit/`**: Audit logging and governance
- **`health/`**: Health checking and monitoring

## Architecture Overview

```ascii
┌─────────────────┐
│    Your App     │
└────────┬────────┘
         │
┌────────┴────────┐
│  Plugin Runtime  │
├─────────────────┤
│Security & Audit │
├─────────────────┤
│   Lifecycle     │
├─────────────────┤
│Transport Layer  │
└────────┬────────┘
         │
┌────────┴────────┐
│    shmipc-go    │
└─────────────────┘
```

## Key Features by Package

### lifecycle/

- Plugin loading and unloading
- Hot reload coordination
- State management
- Dependency resolution

### security/

- SHA256 validation
- Cosign signature verification
- Permission management
- Resource isolation

### memory/

- Shared memory segment management
- Memory isolation
- Resource limits
- Buffer pooling

### transport/

- Transport abstraction
- Protocol handlers
- Connection management
- Fallback mechanisms

### audit/

- Operation logging
- Security events
- Performance metrics
- Compliance tracking

### health/

- Health checks
- Resource monitoring
- Alert generation
- Status reporting

## Usage Examples

### Basic Plugin Loading

```go
import (
    "github.com/srediag/plugin-shm/pkg/lifecycle"
    "github.com/srediag/plugin-shm/pkg/security"
)

runtime := lifecycle.NewRuntime(lifecycle.Config{
    Security: security.DefaultConfig(),
})

plugin, err := runtime.LoadPlugin("my-plugin")
```

### Security Configuration

```go
import "github.com/srediag/plugin-shm/pkg/security"

config := security.Config{
    SignatureValidation: true,
    PublicKey: "/path/to/key.pub",
    Permissions: []string{
        "shared_memory",
        "filesystem_read",
    },
}
```

### Health Monitoring

```go
import "github.com/srediag/plugin-shm/pkg/health"

monitor := health.NewMonitor(health.Config{
    CheckInterval: 5 * time.Second,
    Timeout: 1 * time.Second,
})

monitor.AddCheck("plugin-name", func() error {
    return plugin.HealthCheck()
})
```

## Integration Guidelines

1. **Transport Layer**
   - Use `shmipc-go` for high-performance communication
   - Implement transport interfaces for custom protocols
   - Configure connection pooling appropriately

2. **Security Layer**
   - Always enable signature validation
   - Configure minimal permissions
   - Implement audit logging

3. **Lifecycle Management**
   - Implement proper cleanup in plugins
   - Use graceful shutdown
   - Handle hot reload events

4. **Resource Management**
   - Set appropriate memory limits
   - Configure CPU quotas
   - Monitor resource usage

## Contributing

When contributing to these packages:

1. Maintain backward compatibility
2. Add comprehensive tests
3. Update documentation
4. Follow Go best practices

See [CONTRIBUTING.md](../CONTRIBUTING.md) for details.
