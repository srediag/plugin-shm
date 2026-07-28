# Lifecycle Package

This package manages the complete lifecycle of plugins in Plugin-SHM, from loading to graceful shutdown, leveraging the high-performance `shmipc-go` transport.

## Features

- Plugin loading and unloading
- Hot reload support
- Dependency management
- State tracking
- Graceful shutdown
- Version management

## Core Components

### PluginManager

```go
// Core plugin management interface
type PluginManager interface {
    // Plugin operations
    Load(name string) (*Plugin, error)
    Unload(name string) error
    Reload(name string) error
    
    // Plugin discovery
    List() []PluginInfo
    Get(name string) (*Plugin, error)
    
    // Lifecycle management
    Start() error
    Stop() error
    GracefulShutdown(timeout time.Duration) error
}
```

### StateManager

```go
// Manages plugin states
type StateManager interface {
    GetState(plugin string) State
    SetState(plugin string, state State) error
    WaitForState(plugin string, state State, timeout time.Duration) error
}
```

### DependencyManager

```go
// Manages plugin dependencies
type DependencyManager interface {
    ResolveDependencies(plugin string) ([]string, error)
    ValidateDependencies(plugin string) error
    GetDependencyGraph() (*Graph, error)
}
```

## Usage

### Basic Plugin Management

```go
import "github.com/srediag/plugin-shm/pkg/lifecycle"

manager := lifecycle.NewManager(lifecycle.Config{
    PluginDir: "./plugins",
    EnableHotReload: true,
})

// Load a plugin
plugin, err := manager.Load("my-plugin")
if err != nil {
    log.Fatal("Failed to load plugin:", err)
}

// Hot reload
if err := manager.Reload("my-plugin"); err != nil {
    log.Error("Failed to reload plugin:", err)
}
```

### Dependency Management

```go
// Check dependencies
deps, err := manager.ResolveDependencies("my-plugin")
if err != nil {
    log.Error("Dependency resolution failed:", err)
}

// Load with dependencies
if err := manager.LoadWithDependencies("my-plugin"); err != nil {
    log.Error("Failed to load plugin with dependencies:", err)
}
```

## Plugin States

| State | Description |
|-------|-------------|
| UNLOADED | Plugin is not loaded |
| LOADING | Plugin is being loaded |
| RUNNING | Plugin is active |
| RELOADING | Plugin is being reloaded |
| STOPPING | Plugin is shutting down |
| FAILED | Plugin failed to load/run |

## Configuration

### Plugin Manifest

```yaml
# plugin.yaml
name: my-plugin
version: 1.0.0
dependencies:
  required:
    - name: base-plugin
      version: ">=1.0.0"
  optional:
    - name: extra-plugin
      version: ">=2.0.0"

lifecycle:
  startup_timeout: 5s
  shutdown_timeout: 10s
  hot_reload: true
```

## Best Practices

1. **Plugin Loading**
   - Validate before loading
   - Handle dependencies
   - Proper error handling
   - Version compatibility

2. **State Management**
   - Clear state transitions
   - Timeout handling
   - Proper cleanup
   - State validation

3. **Hot Reload**
   - Zero downtime
   - State preservation
   - Connection handling
   - Rollback support

4. **Shutdown**
   - Graceful shutdown
   - Resource cleanup
   - Connection draining
   - Timeout handling

## Integration

### With Security System

```go
manager.SetSecurityCallback(func(plugin string) error {
    return security.ValidatePlugin(plugin)
})
```

### With Health System

```go
manager.SetHealthCallback(func(plugin string) error {
    return health.CheckPlugin(plugin)
})
```

## Version Management

### Version Compatibility

```go
// Check version compatibility
compatible := lifecycle.CheckVersionCompatibility(
    "1.2.0",    // Required version
    ">=1.0.0",  // Constraint
)
```

### Version Resolution

```go
// Resolve best version
version, err := lifecycle.ResolveBestVersion(
    []string{"1.0.0", "1.1.0", "1.2.0"},
    ">=1.1.0",
)
```

## Error Handling

```go
import "github.com/srediag/plugin-shm/pkg/lifecycle/errors"

switch err := err.(type) {
case *errors.LoadError:
    // Handle load failure
case *errors.DependencyError:
    // Handle dependency issue
case *errors.StateError:
    // Handle invalid state
case *errors.VersionError:
    // Handle version mismatch
}
```

## Events

### Lifecycle Events

```go
manager.OnEvent(lifecycle.EventPluginLoad, func(e Event) {
    log.Info("Plugin loaded:", e.Plugin)
})

manager.OnEvent(lifecycle.EventPluginUnload, func(e Event) {
    log.Info("Plugin unloaded:", e.Plugin)
})
```

## Contributing

When contributing to this package:

1. Maintain backward compatibility
2. Handle edge cases
3. Add comprehensive tests
4. Document state transitions

See [CONTRIBUTING.md](../../CONTRIBUTING.md) for details.
