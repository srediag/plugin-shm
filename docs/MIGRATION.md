# Migration Guide

This guide helps you migrate from the legacy plugin system to Plugin-SHM's new architecture while maintaining high performance and adding security features.

## Overview

Plugin-SHM combines the performance of shmipc-go with enterprise-grade plugin management. The migration process focuses on:

1. Replacing legacy IPC mechanisms with zero-copy shared memory
2. Adding security and governance features
3. Implementing new lifecycle hooks
4. Updating plugin manifests

## Step-by-Step Migration

### 1. Update Dependencies

```go
// go.mod
require (
    github.com/srediag/plugin-shm v1.0.0
)
```

### 2. Replace Legacy IPC

#### Before (Legacy)

```go
// Old direct plugin loading
plugin, err := legacy.Load("./plugin.so")
result := plugin.Call("method")
```

#### After (Plugin-SHM)

```go
import "github.com/srediag/plugin-shm/pkg/shmipc-go"

// New plugin runtime with security
runtime, err := pluginshm.NewRuntime(pluginshm.Config{
    PluginDir: "./plugins",
    Security: pluginshm.SecurityConfig{
        EnableSignatureValidation: true,
    },
})

// Load and use plugin with zero-copy IPC
plugin, err := runtime.LoadPlugin("my-plugin")
result, err := plugin.Call("method", data)
```

### 3. Update Plugin Manifests

Add security metadata to your plugin manifests:

```yaml
# plugin.yaml
name: my-plugin
version: 1.0.0
security:
  signatures:
    - algorithm: sha256
      value: "..."
  permissions:
    - shared_memory
    - filesystem_read
lifecycle:
  startup_timeout: 5s
  graceful_shutdown: true
```

### 4. Implement Lifecycle Hooks

Add the required lifecycle hooks to your plugins:

```go
type Plugin struct {
    // ... your plugin fields
}

func (p *Plugin) OnLoad() error {
    // Initialize plugin resources
    return nil
}

func (p *Plugin) OnUnload() error {
    // Cleanup resources
    return nil
}

func (p *Plugin) HealthCheck() error {
    // Implement health check
    return nil
}
```

### 5. Update Error Handling

Replace legacy error handling with the new structured errors:

```go
import "github.com/srediag/plugin-shm/pkg/errors"

if err := plugin.Call("method"); err != nil {
    switch {
    case errors.IsPluginNotFound(err):
        // Handle missing plugin
    case errors.IsSecurityViolation(err):
        // Handle security violation
    case errors.IsTimeout(err):
        // Handle timeout
    default:
        // Handle unknown error
    }
}
```

### 6. Add Monitoring (Optional)

Enable metrics collection:

```go
import "github.com/srediag/plugin-shm/pkg/metrics"

runtime, err := pluginshm.NewRuntime(pluginshm.Config{
    Metrics: metrics.Config{
        Enable: true,
        Prometheus: true,
    },
})
```

## Performance Considerations

1. **Message Sizes**: Optimize for your use case
   - Small messages (<1KB): Use batch operations
   - Large messages (>1MB): Leverage zero-copy

2. **Connection Pooling**: Reuse connections when possible

   ```go
   pool := shmipc.NewPool(shmipc.PoolConfig{
       MaxActive: 100,
       MaxIdle: 10,
   })
   ```

3. **Hot Reload**: Implement graceful shutdown

   ```go
   runtime.GracefulReload(plugin, timeout)
   ```

## Common Issues

1. **Security Violations**
   - Ensure all plugins are properly signed
   - Update security manifests

2. **Performance Regression**
   - Check message sizes
   - Monitor system resources
   - Use provided benchmarking tools

3. **Compatibility**
   - Test thoroughly on target platforms
   - Verify API compatibility

## Need Help?

- Check our [troubleshooting guide](TROUBLESHOOTING.md)
- Open an issue on GitHub
- Contact support team

## Next Steps

1. Review the [security guide](SECURITY.md)
2. Explore advanced features
3. Consider contributing back
