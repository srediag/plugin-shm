# Common Package

This package provides common interfaces and utilities used across the plugin-shm project.

## Overview

The common package contains general-purpose utilities that are not specific to any particular domain but are useful across multiple packages.

## Components

### Timer Pool

A sync.Pool for timer objects to reduce GC pressure:

```go
timer := common.TimerPool.Get().(*time.Timer)
defer common.TimerPool.Put(timer)
```

### Asynchronous Operations

Functions for non-blocking channel operations:

```go
// Send error without blocking
common.AsyncSendError(errChan, err)

// Signal without blocking
common.AsyncNotify(notifyChan)
```

### Numeric Operations

Functions for numeric comparisons:

```go
min := common.MinUint32(a, b)
max := common.MaxInt(x, y)
```

### String and Byte Operations

Zero-copy string to bytes conversion:

```go
bytes := common.StringToBytes(str)
// Note: The returned byte slice must not be modified
```

### File System Operations

Functions for file system operations:

```go
// Check if path exists
if common.PathExists(path) {
    // Path exists
}

// Safely remove file
if common.SafeRemoveFile(path) {
    // File was removed
}
```

### System Information

Functions for system architecture detection:

```go
if common.IsArmArchitecture() {
    // Running on ARM
}
```

### Logger Interface

The `Logger` interface provides a standardized way to handle logging across the project. It supports multiple log levels and both formatted and unformatted logging.

```go
type Logger interface {
    Error(v interface{})
    Errorf(format string, args ...interface{})
    Warn(v interface{})
    Warnf(format string, args ...interface{})
    Info(v interface{})
    Infof(format string, args ...interface{})
    Debug(v interface{})
    Debugf(format string, args ...interface{})
    Trace(v interface{})
    Tracef(format string, args ...interface{})
}
```

The default implementation is provided in the `internal/logging` package.

#### Log Levels

Log levels are defined as constants in the `LogLevel` type:

```go
type LogLevel int

const (
    LevelTrace LogLevel = iota
    LevelDebug
    LevelInfo
    LevelWarn
    LevelError
    LevelNoPrint
)
```

#### Logger Configuration

The `LoggerConfig` struct allows customization of logger behavior:

```go
type LoggerConfig struct {
    Name      string    // Logger identifier
    Output    io.Writer // Output destination
    Level     LogLevel  // Minimum log level
    CallDepth int       // Stack frames to skip
}
```

For implementation details and usage examples, see the [logging package documentation](../internal/logging/README.md).

## Best Practices

1. Timer Pool Usage
   - Always return timers to the pool after use
   - Reset timers before returning them
   - Don't modify timer duration while in use

2. Async Operations
   - Use for non-critical notifications
   - Don't rely on delivery guarantees
   - Handle channel closure appropriately

3. String to Bytes Conversion
   - Don't modify the returned byte slice
   - Use only for read-only operations
   - Consider lifetime of the source string

4. File Operations
   - Check permissions before operations
   - Handle errors appropriately
   - Clean up resources properly

## Thread Safety

- The TimerPool is thread-safe
- All functions are thread-safe
- String to bytes conversion requires careful handling in concurrent scenarios

## Error Handling

Functions follow these error handling patterns:

- Return bool for operations that can fail safely
- Use explicit error returns for critical operations
- Provide meaningful return values for error cases

## Performance Considerations

1. Timer Pool
   - Reduces allocation overhead
   - Improves GC performance
   - Suitable for high-frequency timer usage

2. String to Bytes
   - Zero-copy operation
   - Memory efficient
   - Care needed with concurrent access

3. Async Operations
   - Non-blocking design
   - Suitable for high-concurrency
   - Low overhead

## Usage Guidelines

1. Always use the interfaces defined in this package rather than concrete implementations
2. Configure log levels appropriately for your environment
3. Use structured logging when possible
4. Include relevant context in log messages
