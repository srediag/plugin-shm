# Buffer Example

This example demonstrates how to use the memory buffer system with a worker pool pattern. It shows:

- Buffer pool creation and management
- Concurrent buffer access
- Prometheus metrics integration
- Data processing with buffers

## Features

- Worker pool with multiple concurrent processors
- Producer-consumer pattern
- Buffer recycling
- Metrics tracking
- Error handling

## Metrics

The example tracks the following metrics:

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `buffer_operations_total` | Counter | `operation` | Number of buffer operations by type |
| `buffer_bytes` | Gauge | `type` | Current buffer sizes in bytes |

Operation types:

- `alloc`: Buffer allocations
- `free`: Buffer returns to pool
- `enqueue`: Data added to processing queue
- `dequeue`: Results retrieved from queue
- `process`: Data processing operations

## Running

```bash
go run main.go
```

The program will:

1. Create a buffer pool
2. Start worker goroutines
3. Process test data
4. Print metrics

## Example Output

```text
Processed: TEST DATA 0
Processed: TEST DATA 1
...
Processed: TEST DATA 19

Metrics:
Operation alloc: 20
Operation free: 20
Operation enqueue: 20
Operation dequeue: 20
Operation process: 20
```

## Implementation Details

### Buffer Pool

```go
pool := memory.NewBufferPool(64 * memory.MB)
```

Creates a buffer pool with 64MB total capacity.

### Workers

```go
workers := 4
jobs := make(chan []byte, 100)
results := make(chan []byte, 100)
```

Creates a worker pool with:

- 4 concurrent workers
- Buffered channels for jobs and results
- Automatic buffer recycling

### Data Processing

Each worker:

1. Gets a buffer from pool
2. Writes input data
3. Processes data (converts to uppercase)
4. Writes processed data back
5. Returns buffer to pool

### Error Handling

The example demonstrates proper error handling:

- Write errors
- Read errors
- Buffer management
- Resource cleanup

## Best Practices Demonstrated

1. Resource Management
   - Buffer pooling
   - Proper cleanup
   - Channel management
   - Goroutine synchronization

2. Monitoring
   - Operation counts
   - Buffer sizes
   - Processing status
   - Performance metrics

3. Concurrency
   - Worker pools
   - Safe buffer access
   - Channel coordination
   - Graceful shutdown

4. Error Handling
   - Operation validation
   - Resource cleanup
   - Error reporting
   - Graceful degradation
