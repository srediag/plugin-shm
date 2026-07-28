# Buffer Migration Example

This example demonstrates how to migrate from legacy buffer interfaces to the modern memory management system. It shows both the old and new approaches side by side.

## Overview

The example includes:

1. Legacy Implementation
   - Uses deprecated `LegacyBuffer` interface
   - Shows old error handling patterns
   - Demonstrates legacy buffer operations

2. Modern Implementation
   - Uses new `ManagedBuffer` interface
   - Shows improved error handling
   - Uses modern buffer pool management

## Code Structure

### Legacy Code

```go
type LegacyProcessor struct {
    buf transport.LegacyBuffer
}

func (p *LegacyProcessor) Process(data []byte) ([]byte, error) {
    n, err := p.buf.WriteBytes(data)
    if err != nil {
        return nil, fmt.Errorf("write failed: %w", err)
    }
    if n != len(data) {
        return nil, fmt.Errorf("incomplete write: wrote %d of %d bytes", n, len(data))
    }
    // ... process data ...
}
```

### Modern Code

```go
type ModernProcessor struct {
    buf memory.ManagedBuffer
}

func (p *ModernProcessor) Process(data []byte) ([]byte, error) {
    if _, err := p.buf.WriteBytes(data); err != nil {
        return nil, fmt.Errorf("write failed: %w", err)
    }
    // ... process data ...
}
```

## Key Differences

1. Interface Names
   - Legacy: `transport.LegacyBuffer`
   - Modern: `memory.ManagedBuffer`

2. Error Handling
   - Legacy: Manual write size checking
   - Modern: Simplified error handling

3. Buffer Management
   - Legacy: Manual buffer management
   - Modern: Pool-based allocation

4. Resource Cleanup
   - Legacy: Manual cleanup required
   - Modern: Automatic cleanup through pool

## Running the Example

```bash
go run main.go
```

Expected output:

```bash
Legacy Processor:
Input: Hello, World!
Output: HELLO, WORLD!

Modern Processor:
Input: Hello, World!
Output: HELLO, WORLD!
```

## Migration Steps

1. Replace Imports

   ```go
   // Old
   import "github.com/srediag/plugin-shm/legacy/pkg/transport"
   // New
   import "github.com/srediag/plugin-shm/pkg/memory"
   ```

2. Update Interface Types

   ```go
   // Old
   buf transport.LegacyBuffer
   // New
   buf memory.ManagedBuffer
   ```

3. Modify Buffer Allocation

   ```go
   // Old
   legacyBuf := transport.NewLegacyBuffer(pool.Get())
   // New
   modernBuf := pool.Get()
   ```

4. Update Error Handling

   ```go
   // Old
   n, err := buf.WriteBytes(data)
   if n != len(data) { ... }
   // New
   _, err := buf.WriteBytes(data)
   ```

## Best Practices

1. Migration
   - Migrate one component at a time
   - Test thoroughly after each change
   - Keep error handling consistent
   - Document changes

2. Testing
   - Run both implementations in parallel
   - Compare outputs
   - Verify resource cleanup
   - Check error cases

3. Performance
   - Monitor memory usage
   - Check buffer allocation patterns
   - Verify cleanup behavior
   - Test under load

## Notes

- The legacy interfaces are deprecated
- Use modern interfaces for new code
- Plan to remove legacy support
- Test thoroughly during migration
