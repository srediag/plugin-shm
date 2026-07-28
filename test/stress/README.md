# Stress Tests

Stress tests for Plugin-SHM to verify system behavior under heavy load and edge conditions.

## Test Categories

### Load Tests (`/load/`)

Tests for system behavior under heavy load.

#### Test Cases

- Concurrent connections
- High message volumes
- Resource utilization
- Long-running operations
- Recovery scenarios
- Performance degradation

### Edge Case Tests (`/edge/`)

Tests for system behavior at boundary conditions.

#### Test Cases

- Maximum message sizes
- Connection limits
- Resource exhaustion
- Error conditions
- Recovery mechanisms
- Timeout scenarios

## Test Configuration

### Load Test Settings

```go
type LoadTestConfig struct {
    Connections    int
    MessageRate    int
    Duration      time.Duration
    MessageSize   int
    Concurrency   int
}

type ResourceMonitoring struct {
    MemoryThreshold  uint64
    CPUThreshold     float64
    FileDescriptors  int
}
```

### Edge Test Settings

```go
type EdgeTestConfig struct {
    MaxMessageSize    int
    ConnectionLimit   int
    TimeoutSettings   TimeoutConfig
    ErrorInjection    []ErrorScenario
}
```

## Running Tests

```bash
# Run all stress tests
go test -v ./test/stress/...

# Run specific test suites
go test -v ./test/stress/load/...
go test -v ./test/stress/edge/...

# Run with resource monitoring
go test -v -tags=stress ./test/stress/...
```

## Test Development Guidelines

### Load Tests

1. Set up monitoring
2. Generate load
3. Monitor resources
4. Verify behavior
5. Clean up

### Edge Tests

1. Configure limits
2. Execute edge cases
3. Verify handling
4. Test recovery
5. Clean up

## Test Patterns

### Load Testing

```go
func TestConcurrentConnections(t *testing.T) {
    config := LoadTestConfig{
        Connections: 1000,
        Duration:   time.Minute,
        MessageSize: 1024,
    }
    
    monitor := NewResourceMonitor()
    defer monitor.Stop()
    
    RunLoadTest(t, config, monitor)
}
```

### Edge Testing

```go
func TestMaxMessageSize(t *testing.T) {
    config := EdgeTestConfig{
        MaxMessageSize: 1 << 30, // 1GB
        TimeoutSettings: TimeoutConfig{
            WriteTimeout: time.Second,
        },
    }
    
    RunEdgeTest(t, config)
}
```

## Resource Monitoring

### Metrics Tracked

- Memory usage
- CPU utilization
- File descriptors
- Network connections
- System load

### Thresholds

```go
var DefaultThresholds = ResourceThresholds{
    MemoryUsage:    0.8,  // 80% of available
    CPUUtilization: 0.9,  // 90% utilization
    FileDescriptors: 1000, // Max open files
}
```

## Best Practices

1. **Resource Management**
   - Monitor system resources
   - Set resource limits
   - Clean up after tests

2. **Test Duration**
   - Run tests long enough
   - Include cool-down periods
   - Monitor for degradation

3. **Error Handling**
   - Expect and handle errors
   - Test recovery mechanisms
   - Verify system stability

4. **Documentation**
   - Document resource requirements
   - Note expected behavior
   - Include failure scenarios

## Adding New Tests

1. Create test file in appropriate directory
2. Implement resource monitoring
3. Add proper cleanup
4. Document resource requirements
5. Update this README

## Reference Implementation

Based on shmipc-go's implementation patterns and Plugin-SHM architecture.
