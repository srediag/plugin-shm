# Internal Transport Package

This package provides the internal implementations of the transport interfaces defined in `pkg/transport`.

## Components

### BlockIO Implementation

Implementation of the `transport.BlockIO` interface using system calls.

#### Key Features

- Direct syscall usage for optimal performance
- Full implementation of blocking I/O operations
- File descriptor management
- Error handling with detailed context

#### Implementation Details

```go
type blockIO struct {
    fd      int
    config  transport.BlockIOConfig
    timeout time.Duration
}
```

### System Call Wrappers

The package provides optimized wrappers around system calls:

- `syscall.Read`
- `syscall.Write`
- `syscall.Sendmsg`
- `syscall.Recvmsg`

### Error Handling

Detailed error handling for system calls with:

- Context preservation
- Error wrapping
- Resource cleanup
- Recovery mechanisms

## Testing

The implementation is tested in:

- Unit tests: `test/unit/transport/block_io_test.go`
- Integration tests: `test/integration/transport/block_io_test.go`
- Stress tests: `test/stress/transport/block_io_test.go`

## Performance Considerations

1. Minimal allocations
2. Direct system calls
3. Buffer reuse
4. Proper error handling without panic

## Security

- File descriptor validation
- Resource limit checks
- Proper cleanup
- Error containment

## Reference Implementation

Based on shmipc-go's block_io.go implementation patterns:

- Zero-copy where possible
- Efficient buffer management
- System call optimization
