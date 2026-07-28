# Plugin-SHM Examples

This directory contains example implementations and best practices for using Plugin-SHM. Each example demonstrates different aspects of the plugin system while leveraging the high-performance `shmipc-go` transport.

## Example Structure

```bash
examples/
├── basic/
│   ├── host/         # Basic host application
│   └── plugin/       # Simple plugin implementation
├── security/
│   ├── signing/      # Plugin signing examples
│   └── permissions/  # Permission configuration
├── lifecycle/
│   ├── hot-reload/   # Hot reload implementation
│   └── graceful/     # Graceful shutdown
├── performance/
│   ├── batch/        # Batch processing
│   └── streaming/    # Streaming data
└── monitoring/
    ├── metrics/      # Metrics collection
    └── health/       # Health checking
```

## Basic Example

### Host Application

```go
package main

import (
    "github.com/srediag/plugin-shm/pkg/lifecycle"
    "github.com/srediag/plugin-shm/pkg/security"
)

func main() {
    // Initialize runtime
    runtime := lifecycle.NewRuntime(lifecycle.Config{
        PluginDir: "./plugins",
        Security: security.Config{
            EnableSignatureValidation: true,
        },
    })

    // Load plugin
    plugin, err := runtime.LoadPlugin("example-plugin")
    if err != nil {
        log.Fatal(err)
    }

    // Use plugin
    result, err := plugin.Call("Greet", "World")
    fmt.Println(result) // "Hello, World!"
}
```

### Plugin Implementation

```go
package main

import "github.com/srediag/plugin-shm/pkg/plugin"

type ExamplePlugin struct {
    plugin.Base
}

func (p *ExamplePlugin) Greet(name string) string {
    return "Hello, " + name + "!"
}

func main() {
    plugin.Serve(&ExamplePlugin{})
}
```

## Security Examples

### Plugin Signing

```bash
# Generate keys
cosign generate-key-pair

# Sign plugin
cosign sign --key cosign.key ./plugins/example-plugin.so
```

### Permission Configuration

```yaml
# plugin.yaml
permissions:
  allow:
    - shared_memory
    - filesystem_read:
        paths: ["/data"]
  deny:
    - network_connect
```

## Performance Examples

### Batch Processing

```go
// Configure batch processing
runtime.SetBatchConfig(BatchConfig{
    Size: 1000,
    Interval: time.Millisecond * 100,
})

// Send batch
batch := []Message{...}
results, err := plugin.CallBatch("ProcessBatch", batch)
```

### Streaming

```go
// Create stream
stream, err := plugin.CreateStream("DataStream")

// Send data
for data := range dataChannel {
    err := stream.Send(data)
}
```

## Monitoring Examples

### Health Checks

```go
monitor := health.NewMonitor(health.Config{
    CheckInterval: 5 * time.Second,
})

monitor.AddCheck("example-plugin", func() error {
    return plugin.HealthCheck()
})
```

### Metrics Collection

```go
metrics := metrics.NewCollector(metrics.Config{
    Prometheus: true,
    Path: "/metrics",
})

metrics.RegisterPlugin(plugin)
```

## Running Examples

1. Build the examples:

   ```bash
   make examples
   ```

2. Run a specific example:

   ```bash
   cd examples/basic
   ./run.sh
   ```

## Best Practices Demonstrated

1. **Proper Error Handling**
   - Always check errors
   - Implement proper cleanup
   - Use context for cancellation

2. **Security**
   - Sign all plugins
   - Use minimal permissions
   - Validate inputs

3. **Performance**
   - Use batch operations when possible
   - Configure appropriate buffer sizes
   - Monitor resource usage

4. **Monitoring**
   - Implement health checks
   - Collect metrics
   - Set up alerts

## Contributing Examples

When adding new examples:

1. Create a new directory
2. Add comprehensive documentation
3. Include test cases
4. Update this README

See [CONTRIBUTING.md](../CONTRIBUTING.md) for more details.
