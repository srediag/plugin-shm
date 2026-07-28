# Functional Tests Structure

This directory contains the functional tests migrated from the shmipc-go reference implementation. Each test category is organized in its own directory with specific test cases and configurations.

## Test Categories

### 1. Performance Tests (`/test/performance/`)

Benchmarking and performance measurement tests.

#### 1.1 Ping-Pong Tests

- **SHMIPC Tests** (`/test/performance/shmipc/`)
  - Small Messages (64B-1KB)
  - Medium Messages (4KB-64KB)
  - Large Messages (256KB-1MB)
  - Very Large Messages (4MB)
  
- **UDS Comparison Tests** (`/test/performance/uds/`)
  - Parallel implementations
  - Size-based comparisons
  - Resource utilization metrics

### 2. Integration Tests (`/test/integration/`)

Tests that verify component interaction and system behavior.

#### 2.1 Plugin Lifecycle

- Plugin loading/unloading
- Hot restart capabilities
- Resource cleanup
- Error handling

#### 2.2 Transport Layer

- Connection management
- Buffer handling
- Stream operations
- Session management

### 3. Unit Tests (`/test/unit/`)

Individual component and function tests.

#### 3.1 Memory Management

- Buffer allocation
- Memory mapping
- Resource cleanup
- Memory leak prevention

#### 3.2 Protocol Implementation

- Message framing
- Error handling
- Protocol versioning
- Connection negotiation

### 4. Stress Tests (`/test/stress/`)

System behavior under heavy load and edge conditions.

#### 4.1 Load Testing

- Multiple concurrent connections
- Large message volumes
- Resource exhaustion scenarios
- Recovery testing

#### 4.2 Edge Cases

- Maximum message sizes
- Connection limits
- Error conditions
- Resource constraints

## Test Configuration

### Environment Setup

```go
type TestConfig struct {
    QueueCapacity         int           // Default: 65535
    WriteTimeout         time.Duration  // Default: 1s
    SharedMemoryBuffer   int64         // Default: 256MB
    MemoryMappingType    string        // Default: memfd
    BufferSliceConfig    []SizePercent // Default distribution
}

type SizePercent struct {
    Size      int
    Percentage int
}
```

### Default Test Parameters

```go
defaultTestConfig := TestConfig{
    QueueCapacity:       65535,
    WriteTimeout:        time.Second,
    SharedMemoryBuffer:  256 << 20, // 256MB
    MemoryMappingType:   "memfd",
    BufferSliceConfig: []SizePercent{
        {Size: messageSize + 256, Percentage: 70},
        {Size: 16 << 10, Percentage: 20},
        {Size: 64 << 10, Percentage: 10},
    },
}
```

## Running Tests

### Prerequisites

- Linux environment (kernel 4.x+)
- Go 1.16+
- Sufficient shared memory resources
- Root permissions for some tests

### Basic Test Execution

```bash
# Run all tests
go test ./test/...

# Run specific test category
go test ./test/performance/...
go test ./test/integration/...
go test ./test/unit/...
go test ./test/stress/...

# Run with race detection
go test -race ./test/...
```

### Performance Test Execution

```bash
# Run benchmarks
go test -bench=. ./test/performance/...

# Run with memory profiling
go test -bench=. -benchmem ./test/performance/...

# Run specific size tests
go test -bench=BenchmarkParallelPingPong1KB ./test/performance/...
```

## Test Development Guidelines

1. **Test Independence**
   - Each test should be self-contained
   - Clean up resources after completion
   - Avoid dependencies between tests

2. **Resource Management**
   - Proper cleanup in defer statements
   - Check for resource leaks
   - Handle error conditions

3. **Documentation**
   - Clear test descriptions
   - Document test prerequisites
   - Include example usage

4. **Configuration**
   - Use environment variables for configuration
   - Document configuration options
   - Provide sensible defaults

## Contributing New Tests

1. Create a new test file in the appropriate directory
2. Follow the existing test patterns
3. Include documentation and examples
4. Ensure proper resource cleanup
5. Add the test to this README

## References

- [Go Testing Package](https://golang.org/pkg/testing/)
- [Go Benchmarking](https://golang.org/pkg/testing/#hdr-Benchmarks)
- [Original shmipc-go Implementation](https://github.com/cloudwego/shmipc-go)
