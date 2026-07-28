# Performance Tests

This directory contains performance benchmarks migrated from the shmipc-go reference implementation.

## Test Structure

### SHMIPC Tests (`/shmipc/`)

Implementation of parallel ping-pong tests using shared memory IPC.

#### Test Cases

- Message sizes from 64B to 4MB
- Parallel execution patterns
- Zero-copy operations
- Buffer management efficiency

### UDS Tests (`/uds/`)

Unix Domain Socket implementation for performance comparison.

#### Test Cases

- Matching message size range (64B-4MB)
- Parallel execution for comparison
- Resource utilization tracking

## Configuration

### SHMIPC Settings

```go
type ShmIPCConfig struct {
    QueueCap             uint32        // 65535
    WriteTimeout         time.Duration // 1s
    ShareMemoryBufferCap uint32        // 256MB/512MB
    MemMapType          string        // memfd
    BufferSliceSizes    []*SizePercentPair
}
```

### Test Parameters

- Concurrent goroutines: Based on GOMAXPROCS
- Iteration count: Automatically determined by benchmark duration
- Memory profiling: Optional with -benchmem flag

## Running Tests

```bash
# Run all performance tests
go test -v ./test/performance/...

# Run specific implementation tests
go test -v ./test/performance/shmipc/...
go test -v ./test/performance/uds/...

# Run with memory profiling
go test -v -benchmem ./test/performance/...
```

## Adding New Tests

1. Create test file in appropriate directory
2. Follow existing benchmark patterns
3. Include setup and cleanup
4. Document specific test parameters
5. Add to this README

## Reference Implementation

See [shmipc-go bench_test.go](https://github.com/cloudwego/shmipc-go/blob/main/bench_test.go)
