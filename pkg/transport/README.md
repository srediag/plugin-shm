# pkg/transport

This package will provide all transport-layer logic for plugin communication, including shared memory, TCP, and future QUIC support.

## TODO: Migration from `pkg/plugin`

- [ ] Migrate and refactor `stream.go` (core stream transport logic)
- [ ] Migrate and refactor `queue.go` (queue-based transport)
- [ ] Migrate and refactor `listener.go` and `net_listener.go` (network listeners)
- [ ] Migrate and refactor `protocol_manager.go`, `protocol_event.go`, `protocol_initializer.go` (protocol negotiation and events)
- [ ] Migrate and refactor `epoll_linux.go`, `event_dispatcher_linux.go`, `event_dispatcher_race_linux.go` (Linux event/epoll dispatch)

## TODO: New Features/Interfaces

- [ ] Define a pluggable `Transport` interface (for SHM, TCP, QUIC, etc.)
- [ ] Add OpenTelemetry metrics/tracing for all transports
- [ ] Add QUIC transport support (future)
- [ ] Add secure channel support (TLS, mTLS)
- [ ] Add connection pooling and backpressure handling
- [ ] Add transport-level error handling and recovery

# Transport Package

The transport package provides interfaces and implementations for reliable data transport between processes using shared memory.

## Overview

The transport package implements the communication protocol and session management for inter-process communication. It handles message framing, stream multiplexing, and error handling.

## Protocol Specification

### Version Control

- Current Protocol Version: 2
- Maximum Supported Version: 3
- Protocol Magic Number: 0x7758 (used for message validation)

### Message Format

Messages follow a standard header format:

``` ascii
+----------------+----------------+----------------+----------------+
|    Length     |     Magic     |    Version    |     Type      |
|    (4 bytes)  |    (2 bytes)  |    (1 byte)   |    (1 byte)   |
+----------------+----------------+----------------+----------------+
|                         Payload Data                           |
+----------------+----------------+----------------+----------------+
```

### Session States

- `StateDefault`: Normal operating state
- `StateHotRestart`: Hot restart in progress
- `StateHotRestartDone`: Hot restart completed

## Configuration Constants

### Queue Settings

- Default Queue Capacity: 8192 elements

### Hot Restart Parameters

- Check Timeout: 2 seconds
- Check Interval: 100ms
- Session Rebuild Interval: 60 seconds

### File System Limits

- Maximum File Name Length: 255 bytes
- Maximum Epoch Info Length: 48 bytes
- Maximum Queue Info Length: 27 bytes
- Epoch ID Length: 8 bytes

## Key Components

### Session Management

Sessions represent active communication channels between processes, with features for:

- Connection establishment and handshaking
- Stream multiplexing
- Health monitoring
- Hot restart capability

### Stream Handling

Streams provide multiplexed communication channels within a session, supporting:

- Bidirectional communication
- Flow control
- Callback-based event handling

## Error Handling

The package defines several categories of errors:

### Protocol Errors

- `ErrInvalidVersion`: Invalid protocol version received
- `ErrInvalidMsgType`: Invalid message type received

### Session Errors

- `ErrSessionShutdown`: Session has been terminated
- `ErrSessionUnhealthy`: Session is overloaded
- `ErrInHandshakeStage`: Session not fully initialized

### Stream Errors

- `ErrStreamsExhausted`: No more stream IDs available
- `ErrStreamClosed`: Stream has been closed
- `ErrEndOfStream`: No more data available
- `ErrStreamCallbackExists`: Duplicate callback registration

### I/O Errors

- `ErrTimeout`: I/O deadline reached
- `ErrConnectionWriteTimeout`: Write operation timed out
- `ErrNotEnoughData`: Partial read occurred
- `ErrQueueFull`: I/O processing queue at capacity

## Usage

```go
// Example session setup
config := transport.SessionConfig{
    // Configuration parameters
}

session, err := transport.NewSession(config)
if err != nil {
    log.Fatal(err)
}
defer session.Close()

// Open a stream
stream, err := session.OpenStream()
if err != nil {
    switch err {
    case transport.ErrSessionUnhealthy:
        // Handle session overload
    case transport.ErrStreamsExhausted:
        // Handle stream limit reached
    default:
        log.Fatal(err)
    }
}

// Use the stream
if err := stream.Write(data); err != nil {
    if err == transport.ErrConnectionWriteTimeout {
        // Handle write timeout
    }
    log.Fatal(err)
}
```

## Best Practices

1. Always check protocol version compatibility
2. Handle session state transitions properly
3. Respect file system limitations
4. Use appropriate queue capacities
5. Implement proper error handling
6. Monitor hot restart progress

## Components

### BlockIO Interface

Provides blocking I/O operations with proper error handling and timeout support.

```go
type BlockIO interface {
    ReadFull(data []byte) error
    WriteFull(data []byte) error
    SendFileDescriptor(fd int) error
    ReadFileDescriptor() (fd int, err error)
}
```

#### Features

- Full data reading/writing guarantees
- File descriptor passing support
- Configurable timeouts
- Error handling with detailed messages

#### Usage

```go
config := BlockIOConfig{
    ReadTimeout: time.Second,
    WriteTimeout: time.Second,
    BufferSize: 4096,
}

bio := NewBlockIO(fd, config)

// Read exact amount of data
err := bio.ReadFull(buffer)

// Write all data
err = bio.WriteFull(data)

// Send file descriptor
err = bio.SendFileDescriptor(fileFd)

// Read file descriptor
fd, err := bio.ReadFileDescriptor()
```

### Configuration

```go
type BlockIOConfig struct {
    ReadTimeout  time.Duration
    WriteTimeout time.Duration
    BufferSize   int
}
```

## Error Handling

The package provides detailed error messages for common failure scenarios:

- Incomplete reads/writes
- EOF conditions
- System call failures
- File descriptor operations

## Best Practices

1. Always check returned errors
2. Use appropriate buffer sizes
3. Configure timeouts based on use case
4. Clean up file descriptors properly

## Migration from Legacy

This package replaces the following functions from shmipc-go:

- `blockReadFull`
- `blockWriteFull`
- `sendFd`
- `blockReadOutOfBoundForFd`

Use the `BlockIO` interface instead of direct function calls for better maintainability and testing.

## Testing

See `test/unit/transport/block_io_test.go` for example usage and test patterns.

## Metrics and Monitoring

The package includes comprehensive metrics collection through the `Monitor` interface:

### Performance Metrics

- Event counts (received/sent)
- Bytes transferred (received/sent)
- Queue sizes (send/receive)

### Stability Metrics

- Memory allocation errors
- Fallback operations (read/write)
- Connection errors
- Queue overflows
- Active streams
- Hot restart statistics

### Memory Usage

- Total capacity
- Current usage

## Usage

To implement custom monitoring:

```go
type CustomMonitor struct {
    // ... your fields
}

func (m *CustomMonitor) OnEmitMetrics(perf Performance, stability Stability, memory Memory, session interface{}) {
    // Handle metrics
}

func (m *CustomMonitor) Flush() error {
    // Flush metrics to storage/aggregator
    return nil
}
```

## Best Practices

1. Implement atomic operations for thread safety
2. Regular metric collection intervals (recommended: 15-60 seconds)
3. Proper error handling for metric collection failures
4. Resource cleanup in Flush() implementation

## Example

```go
monitor := &CustomMonitor{}
transport := NewTransport(WithMonitor(monitor))
```

## Epoller Abstraction

This package provides a portable interface for epoll-based event notification:

- `Epoller` interface for event-driven I/O
- Linux implementation in `internal/transport/epoll_linux.go`
- Use `NewEpoller()` to obtain an instance

Example:

```go
epoller := transport.NewEpoller()
err := epoller.Ctl(epfd, op, fd, &event)
n, err := epoller.Wait(epfd, events, timeout)
```

---

### 4. Compatibilidade Legacy

Se necessário, crie um stub em `/legacy/pkg/transport/epoll.go`:

```go
package transport

type Epoller interface {
 Ctl(epfd, op, fd int, event *Event) error
 Wait(epfd int, events []Event, msec int) (int, error)
}

type Event struct {
 Events uint32
 Data   [8]byte
}
```

## Event Dispatcher

The transport package provides an event-driven dispatcher for managing connections:

- `EventDispatcher` interface for event loop management
- `EventConn` abstraction for connections
- `EventConnCallback` for event-driven callbacks

Example:

```go
dispatcher := transport.NewEventDispatcher()
go dispatcher.RunLoop()
conn := dispatcher.NewConnection(fd)
conn.SetCallback(myCallback)
```
