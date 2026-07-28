# Plugin-SHM API Reference

This directory contains the public API definitions and interfaces for Plugin-SHM. These APIs provide a stable contract between host applications and plugins, built on top of the high-performance `shmipc-go` transport layer.

## API Structure

```bash
api/
├── plugin/       # Plugin interface definitions
├── runtime/      # Runtime API contracts
├── transport/    # Transport layer abstractions
├── security/     # Security interface definitions
└── metrics/      # Monitoring and metrics APIs
```

## Core Interfaces

### Plugin Interface

```go
type Plugin interface {
    // Lifecycle methods
    OnLoad() error
    OnUnload() error
    
    // Health checking
    HealthCheck() error
    
    // Core functionality
    Call(method string, args ...interface{}) (interface{}, error)
    Stream(method string) (Stream, error)
}
```

### Runtime Interface

```go
type Runtime interface {
    // Plugin management
    LoadPlugin(name string) (Plugin, error)
    UnloadPlugin(name string) error
    ReloadPlugin(name string) error
    
    // Plugin discovery
    ListPlugins() []PluginInfo
    GetPlugin(name string) (Plugin, error)
    
    // Runtime management
    Start() error
    Stop() error
    
    // Configuration
    Configure(config Config) error
}
```

### Transport Interface

```go
type Transport interface {
    // Connection management
    Connect() error
    Disconnect() error
    
    // Data transfer
    Send(data []byte) error
    Receive() ([]byte, error)
    
    // Stream operations
    CreateStream() (Stream, error)
    AcceptStream() (Stream, error)
}
```

## Version Compatibility

| API Version | Go Version | Features |
|------------|------------|----------|
| v1.0.0     | 1.21+      | Base functionality |
| v1.1.0     | 1.21+      | Security features |
| v1.2.0     | 1.21+      | Metrics & monitoring |

## Usage Examples

### Implementing a Plugin

```go
type MyPlugin struct {
    plugin.Base
}

func (p *MyPlugin) OnLoad() error {
    // Initialize resources
    return nil
}

func (p *MyPlugin) OnUnload() error {
    // Cleanup
    return nil
}

func (p *MyPlugin) HealthCheck() error {
    // Check plugin health
    return nil
}
```

### Using the Runtime

```go
runtime := api.NewRuntime(api.Config{
    PluginDir: "./plugins",
    Security: api.SecurityConfig{
        EnableSignatureValidation: true,
    },
})

plugin, err := runtime.LoadPlugin("my-plugin")
if err != nil {
    log.Fatal(err)
}
```

### Custom Transport

```go
type CustomTransport struct {
    transport.Base
}

func (t *CustomTransport) Send(data []byte) error {
    // Implement custom send logic
    return nil
}

func (t *CustomTransport) Receive() ([]byte, error) {
    // Implement custom receive logic
    return nil, nil
}
```

## Security Considerations

1. **Plugin Validation**

   ```go
   type Validator interface {
       ValidatePlugin(path string) error
       VerifySignature(path string, key []byte) error
   }
   ```

2. **Permission System**

   ```go
   type Permission interface {
       Check(action string) error
       Grant(action string) error
       Revoke(action string) error
   }
   ```

## Metrics and Monitoring

1. **Health Checks**

   ```go
   type HealthChecker interface {
       Check() error
       Status() Status
       LastCheck() time.Time
   }
   ```

2. **Metrics Collection**

   ```go
   type MetricsCollector interface {
       RecordLatency(method string, duration time.Duration)
       RecordError(method string, err error)
       RecordBytes(direction string, bytes int64)
   }
   ```

## Best Practices

1. **API Stability**
   - Use semantic versioning
   - Maintain backward compatibility
   - Document breaking changes

2. **Error Handling**
   - Use typed errors
   - Provide context
   - Handle edge cases

3. **Performance**
   - Minimize allocations
   - Use efficient data structures
   - Optimize hot paths

4. **Security**
   - Validate all inputs
   - Use secure defaults
   - Implement proper access control

## Contributing

When contributing to the API:

1. Maintain backward compatibility
2. Add comprehensive tests
3. Update documentation
4. Follow Go interface design principles

See [CONTRIBUTING.md](../CONTRIBUTING.md) for details.

## API Documentation

Full API documentation is available at:

- [GoDoc](https://pkg.go.dev/github.com/srediag/plugin-shm/api)
- [API Reference](https://srediag.github.io/plugin-shm/api/)
