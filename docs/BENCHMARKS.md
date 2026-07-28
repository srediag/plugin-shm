# Benchmark Documentation

This document provides detailed information about the benchmarking system used in Plugin-SHM, which leverages the high-performance capabilities of shmipc-go.

## Overview

The benchmarking system is designed to measure and compare the performance of two IPC mechanisms:

1. Shared Memory IPC (SHMIPC)
2. Unix Domain Sockets (UDS)

Both implementations are tested using a parallel ping-pong pattern, where multiple goroutines simultaneously exchange messages of various sizes.

## Benchmark Configuration

### Default Settings

```go
func benchmarkConfig() *Config {
    c := DefaultConfig()
    c.QueueCap = 65535
    c.ConnectionWriteTimeout = time.Second
    c.ShareMemoryBufferCap = 256 << 20  // 256MB
    c.MemMapType = MemMapTypeMemFd
    return c
}
```

For large messages (≥4MB), the shared memory buffer is automatically increased to 512MB.

### Buffer Slice Distribution

The system uses an optimized buffer slice distribution strategy:

```go
config.BufferSliceSizes = []*SizePercentPair{
    {likelySize + 256, 70},  // 70% optimized for expected message size
    {16 << 10, 20},          // 20% for 16KB messages
    {64 << 10, 10},          // 10% for 64KB messages
}
```

## Test Methodology

### Parallel Ping-Pong Pattern

The benchmark implements a parallel ping-pong pattern where:

1. Multiple client goroutines send messages concurrently
2. Server echoes back each message
3. Performance is measured in terms of operations per second and bytes per second

### Message Size Categories

Tests cover a wide range of message sizes:

- Small messages (64B - 1KB)
- Medium messages (4KB - 64KB)
- Large messages (256KB - 1MB)
- Very large messages (4MB)

## Running the Benchmarks

### Prerequisites

- Linux environment (kernel version 4.x or later recommended)
- Go 1.16 or later
- Sufficient shared memory resources

### Basic Usage

```bash
# Run all benchmarks
go test -bench=. -benchmem

# Run specific size category
go test -bench=BenchmarkParallelPingPongByShmipc1KB -benchmem

# Run comparison between SHMIPC and UDS
go test -bench=BenchmarkParallelPingPongBy.*1KB -benchmem
```

### Advanced Options

```bash
# Run with custom iterations
go test -bench=. -benchtime=10s

# Run with CPU profiling
go test -bench=. -cpuprofile=cpu.prof

# Run with memory profiling
go test -bench=. -memprofile=mem.prof
```

## Implementation Details

### SHMIPC Implementation

The SHMIPC benchmarks use a specialized session setup:

```go
func newBenchmarkClientServer(likelySize uint32) (client, server *Session) {
    config := benchmarkConfig()
    // Configure based on message size
    if likelySize >= 4<<20 {
        config.ShareMemoryBufferCap = 512 << 20
    }
    // ... setup connection and sessions
}
```

Key features:

- Zero-copy data transfer
- Optimized buffer management
- Automatic session cleanup

### UDS Implementation

The UDS benchmarks provide a baseline comparison:

```go
func benchmarkParallelPingPongByUds(b *testing.B, reqSize, respSize int) {
    // ... setup UDS server and client
    b.RunParallel(func(pb *testing.PB) {
        // ... perform parallel ping-pong operations
    })
}
```

## Performance Considerations

### Memory Management

- Buffer slices are pre-allocated and reused
- Zero-copy operations minimize memory pressure
- Automatic buffer release mechanisms prevent memory leaks

### System Calls

- Batch operations reduce system call overhead
- Memory-mapped files minimize context switches
- Non-blocking I/O for optimal performance

### Concurrency

- Lock-free algorithms where possible
- Efficient goroutine scheduling
- Proper resource cleanup

## Interpreting Results

When analyzing benchmark results, consider:

1. **Operations/sec**: Higher is better
2. **Bytes/sec**: Actual data throughput
3. **Allocations/op**: Lower is better
4. **Latency**: Average time per operation

## Known Limitations

1. Performance may vary based on:
   - System resources
   - CPU core count
   - Memory configuration
   - Kernel settings

2. Very large messages (>4MB) require additional configuration

## Best Practices

1. Run benchmarks on a quiet system
2. Use consistent hardware configurations
3. Run multiple iterations for stable results
4. Monitor system resources during tests

## Future Improvements

1. Additional benchmark patterns
2. Cross-platform comparison tests
3. Network vs. IPC comparison benchmarks
4. Custom workload generators

## References

- [Go Benchmarking Documentation](https://golang.org/pkg/testing/#hdr-Benchmarks)
- [Linux Shared Memory Documentation](https://man7.org/linux/man-pages/man7/shm_overview.7.html)
- [Unix Domain Sockets Documentation](https://man7.org/linux/man-pages/man7/unix.7.html)
