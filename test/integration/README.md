# Integration Tests

Integration tests for Plugin-SHM focusing on component interaction and system behavior.

## Test Categories

### Lifecycle Tests (`/lifecycle/`)

Tests for plugin lifecycle management.

#### Test Cases

- Plugin initialization
- Hot restart process
- Graceful shutdown
- Resource cleanup
- Error recovery
- State management

### Transport Tests (`/transport/`)

Tests for transport layer functionality.

#### Test Cases

- Connection establishment
- Stream management
- Buffer handling
- Session management
- Error handling
- Protocol compliance

## Test Configuration

### Lifecycle Test Settings

```go
type LifecycleTestConfig struct {
    PluginPath    string
    HotRestartEnv map[string]string
    SecurityOpts  SecurityConfig
    Timeouts      TimeoutConfig
}

type TimeoutConfig struct {
    InitTimeout      time.Duration
    ShutdownTimeout  time.Duration
    RestartTimeout   time.Duration
}
```

### Transport Test Settings

```go
type TransportTestConfig struct {
    BufferConfig  BufferSettings
    Protocol      ProtocolVersion
    Timeouts      ConnectionTimeouts
}
```

## Running Tests

```bash
# Run all integration tests
go test -v ./test/integration/...

# Run specific test suites
go test -v ./test/integration/lifecycle/...
go test -v ./test/integration/transport/...

# Run with increased verbosity
go test -v -count=1 ./test/integration/...
```

## Test Development Guidelines

### Lifecycle Tests

1. Initialize plugin environment
2. Execute lifecycle operation
3. Verify state changes
4. Clean up resources

### Transport Tests

1. Set up connection pairs
2. Execute transport operations
3. Verify data integrity
4. Clean up connections

## Adding New Tests

1. Create test file in appropriate directory
2. Implement test setup and teardown
3. Add test cases following patterns
4. Document test requirements
5. Update this README

## Reference Implementation

Based on shmipc-go's implementation patterns and Plugin-SHM architecture.
