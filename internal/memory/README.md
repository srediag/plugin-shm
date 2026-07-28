# Internal Memory Package

This package provides internal implementations of memory management primitives for Plugin-SHM. It contains low-level memory operations and platform-specific code that should not be used directly by plugin authors.

## Overview

The internal memory package implements the core memory management functionality used by the public `pkg/memory` API. It handles:

- Low-level shared memory operations
- Platform-specific memory mapping
- Memory protection and locking
- Memory allocation strategies
- Buffer management internals
- Memory debugging and leak detection

## Components

### Buffer Management

The package implements a sophisticated buffer management system:

```go
// Buffer manager interface
type BufferManager interface {
    AllocBuffer(size uint32) (Buffer, error)
    RecycleBuffer(buf Buffer)
    RemainSize() uint32
    Close() error
}

// Buffer interface for memory blocks
type Buffer interface {
    Data() []byte
    Size() uint32
    Cap() uint32
    Reset()
}
```

### Buffer Header Layout

Each buffer in shared memory has a header with the following layout:

```text
Offset  Size    Description
0       4       Buffer size (uint32)
4       1       Flags (uint8)
        - Bit 0: In use
        - Bit 1: Has next buffer
        - Bit 2: Corrupted
8       4       Next buffer offset (uint32)
12      8       Reserved
20      N       Buffer data
```

### Memory Mapping

The package supports multiple memory mapping strategies:

1. MemFD (Memory File Descriptor)
   - Linux-specific feature
   - Anonymous file in memory
   - Secure sharing between processes

2. Shared Memory File
   - POSIX shared memory
   - File-backed in /dev/shm
   - Compatible across platforms

### Error Handling

The package provides detailed error handling:

```go
// Error types
type memoryError struct {
    op  string // Operation that failed
    err error  // Underlying error
}

// Common errors
var (
    errNoMoreBuffer     // No available buffers
    errNoLeftSpace      // No space in shared memory
    errFileNameTooLong  // Path too long
    errOSNotSupported   // OS not supported
    errArchNotSupported // Architecture not supported
)
```

### Debugging Support

Built-in debugging features include:

1. Buffer List Analysis
   - Track buffer allocations
   - Detect memory leaks
   - Monitor fragmentation

2. Queue Inspection
   - Monitor queue sizes
   - Track working states
   - Detect deadlocks

3. Memory Corruption Detection
   - Header validation
   - Size verification
   - Flag consistency checks

## Implementation Details

### Buffer Allocation Strategy

The allocator uses a multi-list approach:

1. Lists are organized by buffer size
2. Each list maintains:
   - Free buffer chain
   - Size tracking
   - Usage statistics

### Thread Safety

The implementation ensures thread safety through:

1. Atomic Operations
   - Buffer state changes
   - Queue operations
   - Counter updates

2. Lock Management
   - Fine-grained locking
   - Lock-free reads where possible
   - Deadlock prevention

### Performance Optimizations

1. Memory Layout
   - Cache-line alignment
   - Minimal padding
   - Efficient access patterns

2. Buffer Reuse
   - Pre-allocation
   - Quick recycling
   - Zero-copy where possible

### Memory Mapping

The implementation supports two memory modes:

1. Mapped Memory
   - Uses shared memory regions
   - Zero-copy operations
   - Direct memory access

2. Fallback Mode
   - Uses bytebufferpool when mapping fails
   - Copy-based operations
   - Standard memory allocation

### Memory Management

The implementation includes:

- Zero-copy reads and writes when possible
- Memory compaction on release
- Automatic buffer recycling
- Memory zeroing for security

### Performance Features

1. Buffer Pooling
   - Reuse of buffer objects
   - Minimized allocations
   - Efficient memory usage

2. Zero-Copy Operations
   - Direct memory access
   - Minimal copying
   - Reduced overhead

3. Concurrent Access
   - Lock-free reads when possible
   - Minimal lock contention
   - Efficient synchronization

## Usage Guidelines

When working with this package:

1. Error Handling
   - Always check error returns
   - Use appropriate error types
   - Propagate errors appropriately

2. Resource Management
   - Close managers when done
   - Recycle buffers promptly
   - Monitor memory usage

3. Memory Safety
   - Always use `ReleasePreviousRead()` after using read buffers
   - Check return values for errors
   - Use appropriate buffer sizes
   - Handle cleanup properly

### Error Handling

Common errors to handle:

- `io.EOF`: End of buffer reached
- `io.ErrShortWrite`: Not enough space
- Memory mapping failures

## Security Considerations

The package implements several security measures:

1. Memory Protection
   - Proper permission settings
   - Boundary checks
   - Corruption detection

2. Resource Limits
   - Maximum buffer sizes
   - Queue capacity limits
   - Total memory limits

3. Error Prevention
   - Input validation
   - State verification
   - Safe type conversions

## Contributing

When modifying this package:

1. Follow Memory Safety Rules
   - Validate all offsets
   - Check buffer boundaries
   - Handle alignment properly

2. Maintain Thread Safety
   - Use atomic operations
   - Protect shared state
   - Avoid deadlocks

3. Keep Performance in Mind
   - Minimize allocations
   - Optimize hot paths
   - Consider cache effects

4. Update Documentation
   - Document new features
   - Update examples
   - Explain trade-offs

See [CONTRIBUTING.md](../../CONTRIBUTING.md) for more details.

## Platform Support Matrix

| Feature | Linux | Windows | Darwin |
|---------|-------|---------|---------|
| Huge Pages | ✓ | ✓ | - |
| Memory Lock | ✓ | ✓ | ✓ |
| Execute Protection | ✓ | ✓ | ✓ |
| Memory Pressure | ✓ | - | - |
| NUMA | ✓ | - | - |

## Testing

The package includes:

1. Platform-specific test suites
2. Memory leak detection
3. Stress testing
4. Boundary condition tests

## Internal Use Only

This package is for internal use by Plugin-SHM only. For memory management in plugins, use the public API in `pkg/memory` instead.
