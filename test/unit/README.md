# Unit Tests

Unit tests for individual components and functions of Plugin-SHM.

## Test Categories

### Memory Management Tests (`/memory/`)

Tests for memory-related operations.

#### Test Cases

- Buffer allocation/deallocation
- Memory mapping operations
- Resource tracking
- Memory leak prevention
- Buffer pool management
- Slice operations

### Protocol Tests (`/protocol/`)

Tests for protocol implementation details.

#### Test Cases

- Message framing
- Protocol versioning
- Connection handshaking
- Error handling
- State transitions
- Data validation

## Test Configuration

### Memory Test Settings

```go
type MemoryTestConfig struct {
    BufferSizes    []uint32
    AllocStrategy  string
    PoolConfig     PoolSettings
    Limits         ResourceLimits
}

type ResourceLimits struct {
    MaxBufferSize  uint32
    MaxPoolSize    uint32
    GrowthFactor   float64
}
```

### Protocol Test Settings

```go
type ProtocolTestConfig struct {
    Version        uint32
    Features       []string
    ErrorScenarios []ErrorCase
    Timeouts       TimeoutConfig
}
```

## Running Tests

```bash
# Run all unit tests
go test -v ./test/unit/...

# Run specific test suites
go test -v ./test/unit/memory/...
go test -v ./test/unit/protocol/...

# Run with race detection
go test -race ./test/unit/...
```

## Test Development Guidelines

### Memory Tests

1. Set up test resources
2. Execute memory operations
3. Verify memory state
4. Check for leaks
5. Clean up resources

### Protocol Tests

1. Initialize protocol context
2. Execute protocol operations
3. Verify protocol state
4. Test error conditions
5. Clean up resources

## Test Patterns

### Memory Management

```go
func TestBufferAllocation(t *testing.T) {
    // Setup
    config := NewTestConfig()
    
    // Test
    buffer := AllocateBuffer(config.Size)
    
    // Verify
    assert.NotNil(t, buffer)
    assert.Equal(t, config.Size, buffer.Size())
    
    // Cleanup
    buffer.Release()
}
```

### Protocol Implementation

```go
func TestProtocolHandshake(t *testing.T) {
    // Setup
    ctx := NewTestContext()
    
    // Test
    err := PerformHandshake(ctx)
    
    // Verify
    assert.NoError(t, err)
    assert.Equal(t, expectedState, ctx.State())
}
```

## Adding New Tests

1. Create test file in appropriate directory
2. Follow test patterns above
3. Include proper setup/teardown
4. Document test purpose
5. Update this README

## Best Practices

1. **Test Independence**
   - Each test should be self-contained
   - Avoid shared state between tests
   - Clean up after each test

2. **Resource Management**
   - Track all allocated resources
   - Use defer for cleanup
   - Check for resource leaks

3. **Error Handling**
   - Test both success and failure paths
   - Verify error conditions
   - Check error messages

4. **Documentation**
   - Document test purpose
   - Include example usage
   - Note any special requirements

## Reference Implementation

Based on shmipc-go's implementation patterns and Plugin-SHM architecture.
