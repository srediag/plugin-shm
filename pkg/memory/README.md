# Memory Package

This package provides shared memory management functionality for high-performance IPC communication.

## Overview

The memory package implements buffer pooling and shared memory management for efficient data transfer between processes. It provides interfaces for buffer allocation, recycling, and management of shared memory regions.

## Core Components

### Buffer Management

The package provides several interfaces for managing memory buffers:

#### BufferWriter Interface

```go
type BufferWriter interface {
    Len() int                                  // Current written size
    WriteByte(byte) error                      // Write single byte
    Reserve(size int) ([]byte, error)          // Reserve space for zero-copy
    WriteBytes(data []byte) (n int, err error) // Copy data to buffer
    WriteString(string) error                  // Copy string to buffer
}
```

#### BufferReader Interface

```go
type BufferReader interface {
    Len() int                           // Current unread size
    ReadByte() (byte, error)            // Read single byte
    ReadBytes(size int) ([]byte, error) // Read block of data
    Peek(size int) ([]byte, error)      // Preview without consuming
    Discard(size int) (int, error)      // Skip data
    ReleasePreviousRead()               // Free read memory
    ReadString(size int) (string, error) // Read as string
}
```

#### ManagedBuffer Interface

Combines reader and writer capabilities with memory management:

```go
type ManagedBuffer interface {
    BufferReader
    BufferWriter
    Reset()                // Clear contents
    Release()             // Return to pool
    Cap() uint32          // Buffer capacity
    Size() uint32         // Current size
    SetSize(size uint32)  // Set data size
}
```

#### BufferPool Interface

Manages a pool of reusable buffers:

```go
type BufferPool interface {
    Get() ManagedBuffer           // Get buffer from pool
    Put(buf ManagedBuffer)        // Return buffer to pool
    Cap() uint32                  // Pool capacity
    Len() int                     // Current pool size
}
```

### Buffer Manager

The `BufferManager` interface provides methods for allocating and managing memory buffers:

```go
type BufferManager interface {
    // AllocBuffer allocates a single buffer
    AllocBuffer(size uint32) (Buffer, error)
    // AllocBuffers allocates multiple buffers
    AllocBuffers(size uint32) (BufferList, int64)
    // RecycleBuffer returns a buffer to the pool
    RecycleBuffer(buf Buffer)
    // RecycleBuffers returns multiple buffers to the pool
    RecycleBuffers(bufList BufferList)
    // RemainSize reports available memory
    RemainSize() uint32
    // Stats returns current statistics
    Stats() BufferManagerStats
    // Close releases resources
    Close() error
}
```

### Buffer Interface

The `Buffer` interface represents a memory buffer with methods for:

```go
type Buffer interface {
    // Data returns the buffer's data slice
    Data() []byte
    // Cap returns the buffer's capacity
    Cap() uint32
    // Size returns current data size
    Size() uint32
    // SetSize sets current data size
    SetSize(size uint32)
    // Reset clears the buffer
    Reset()
    // Next returns next buffer in chain
    Next() Buffer
    // SetNext links to another buffer
    SetNext(Buffer)
    // Release returns buffer to pool
    Release()
}
```

## Configuration

### Basic Configuration

```go
config := memory.DefaultConfig()
config.TotalSize = 64 * memory.MB
config.EnableMetrics = true
```

### Memory Settings

- `PathPrefix`: Base path for shared memory files
- `TotalSize`: Total size of shared memory in bytes
- `QueuePath`: Path for queue files
- `QueueCap`: Queue capacity (must be multiple of 8 on ARM)

### Memory Types

The package supports two types of memory mapping:

1. `/dev/shm` based (tmpfs)

   ```go
   config.MapType = memory.MemMapTypeDevShmFile
   ```

2. `memfd` based (Linux 3.17+)

   ```go
   config.MapType = memory.MemMapTypeMemFd
   ```

### Buffer Configuration

```go
config.BufferSizes = []memory.SizePercentPair{
    {Size: 8*memory.KB, Percent: 50},  // 50% for 8KB buffers
    {Size: 32*memory.KB, Percent: 30}, // 30% for 32KB buffers
    {Size: 128*memory.KB, Percent: 20}, // 20% for 128KB buffers
}
```

### Advanced Options

```go
config.LockMemory = true        // Prevent swapping
config.PreallocateMemory = true // Pre-allocate all memory
config.NumaNode = 0             // Specific NUMA node
config.MemoryLimit = 1 * memory.GB // Maximum usage
```

## Monitoring

### Monitor Interface

```go
type Monitor interface {
    OnBufferAlloc(size uint32)
    OnBufferFree(size uint32)
    OnMemoryPressure(used, total uint64)
}
```

### Prometheus Metrics

When metrics are enabled, the following are exposed:

| Metric | Type | Description |
|--------|------|-------------|
| `buffer_allocations_total` | Counter | Total allocations |
| `buffer_frees_total` | Counter | Total frees |
| `memory_usage_bytes` | Gauge | Current usage |
| `memory_pressure_ratio` | Gauge | Memory pressure |
| `memory_pressure_events_total` | Counter | High pressure events |

### Memory Statistics

```go
type BufferManagerStats struct {
    TotalBuffers    uint32    // Total buffers managed
    UsedBuffers     uint32    // Buffers in use
    TotalBytes      uint64    // Total bytes managed
    UsedBytes       uint64    // Bytes in use
    LastAllocation  time.Time // Last allocation time
    LastRecycle     time.Time // Last recycle time
}
```

## Error Handling

### Memory Allocation Errors

```go
var (
    ErrNoMoreBuffer = errors.New("no more buffer available")
    ErrShareMemoryNoLeftSpace = errors.New("no left space in share memory")
    ErrInvalidBufferSize = errors.New("invalid buffer size")
    ErrFileNameTooLong = errors.New("file name too long")
)
```

### System Compatibility Errors

```go
var (
    ErrOSNotSupported = errors.New("operating system not supported")
    ErrArchNotSupported = errors.New("architecture not supported")
)
```

## System Requirements

### Platform Support

- Linux operating system
- AMD64 or ARM64 architecture
- Sufficient memory in /dev/shm

### ARM64 Requirements

- Queue capacity must be multiple of 8
- Buffer sizes must be multiple of 4

### Memory Protection

| Protection | Description |
|------------|-------------|
| NONE | No access |
| READ | Read-only access |
| WRITE | Write-only access |
| READ_WRITE | Full access |
| EXEC | Execution access |

## Usage Examples

### Basic Buffer Usage

```go
// Create a buffer pool
pool := memory.NewBufferPool(64 * memory.MB)

// Get a buffer
buf := pool.Get()
defer pool.Put(buf)

// Write data
buf.WriteString("Hello")
data := []byte("World")
buf.WriteBytes(data)

// Read data
str, _ := buf.ReadString(5)
bytes, _ := buf.ReadBytes(5)
```

### Zero-Copy Writing

```go
// Reserve space for zero-copy write
space, _ := buf.Reserve(1024)
copy(space, data) // Direct memory access
```

### Efficient String Handling

```go
// Reading strings efficiently
str, _ := buf.ReadString(len) // Better than string(buf.ReadBytes(len))

// Writing strings
buf.WriteString(str) // Better than buf.WriteBytes([]byte(str))
```

### Memory Pressure Handling

```go
// Configure memory limits
config.MemoryLimit = 1 * memory.GB
config.EnableMetrics = true

// Monitor memory pressure
monitor := memory.NewPrometheusMonitor("myapp")
config.Monitor = monitor
```

## Best Practices

### Buffer Usage

1. Memory Management
   - Use buffer pools for reuse
   - Release buffers promptly
   - Use zero-copy when possible
   - Monitor memory pressure

2. Performance
   - Use appropriate buffer sizes
   - Prefer ReadString/WriteString
   - Batch operations when possible
   - Release read memory regularly

3. Error Handling
   - Check Reserve() results
   - Handle EOF conditions
   - Validate buffer sizes
   - Clean up resources

### Security Considerations

1. Memory Protection
   - Validate input sizes
   - Clear sensitive data
   - Use memory limits
   - Handle corruption

2. Resource Management
   - Monitor pool usage
   - Set appropriate limits
   - Clean up properly
   - Handle OOM conditions

## Contributing

When contributing to this package:

1. Follow memory safety guidelines
2. Add comprehensive tests
3. Document new features
4. Consider performance impact
5. Handle edge cases

See [CONTRIBUTING.md](../../CONTRIBUTING.md) for details.
