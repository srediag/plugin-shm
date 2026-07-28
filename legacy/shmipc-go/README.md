# Legacy Support Documentation

## 1. Introduction

This document describes the legacy compatibility layers provided by the plugin-shm project. It covers two packages:

1. **Legacy Metrics Package**: Backward compatibility for deprecated monitoring APIs.
2. **Legacy Transport Package**: Adapters for legacy buffer and I/O interfaces.

All legacy APIs are marked deprecated and scheduled for removal; use the modern replacements in `pkg/transport` and `pkg/memory` for new development.

---

## 2. Legacy Metrics Package

### 2.1 Purpose

The `legacy/pkg/metrics` package provides a drop-in replacement for older monitoring implementations while bridging to the new metrics API in `pkg/transport`.

### 2.2 Supported Metrics

- Memory allocation errors
- Fallback operations (read/write)
- Event connection errors
- Queue full errors
- Event polling counts (receive/send)
- Data throughput (bytes in/out)
- Hot-restart success/error rates

### 2.3 Usage

```go
import "github.com/srediag/plugin-shm/legacy/pkg/metrics"

monitor := metrics.NewLegacyMonitor()
config := transport.Config{Monitor: monitor}
transport.Initialize(config)

// Access legacy stats
stats := monitor.GetStats()
```

### 2.4 Migration Guide

1. **Identify Legacy Usage**: Search for `legacy/pkg/metrics.LegacyMonitor`.
2. **Switch to New API**: Replace with `pkg/transport.Monitor` implementation.
3. **Update Imports**: Change `legacy/pkg/metrics` → `pkg/transport`.
4. **Remove Legacy Package**: Remove code and dependencies after migration.

**Example:**

```diff
- monitor := legacy.NewLegacyMonitor()
+ monitor := transport.NewMetricsMonitor()
```

---

## 3. Block I/O Compatibility

### 3.1 Deprecated Functions

```go
// Deprecated: use transport.BlockIO
func BlockReadFull(fd int, data []byte) error

// Deprecated: use transport.BlockIO
func BlockWriteFull(fd int, data []byte) error

// Deprecated: use transport.BlockIO
func SendFd(fd, targetFd int) error

// Deprecated: use transport.BlockIO
func BlockReadOutOfBoundForFd(fd int) (int, error)
```

### 3.2 Migration Path

Replace legacy functions with the new `transport.BlockIO` interface:

```go
bio := transport.NewBlockIO(fd, transport.BlockIOConfig{})
err := bio.ReadFull(data)
```

---

## 4. Legacy Transport Package

### 4.1 Overview

The `legacy/pkg/transport` package adapts the new memory buffers to old buffer interfaces for compatibility during migration.

### 4.2 Deprecated Interfaces

```go
// Deprecated: use pkg/memory managed buffers
type LegacyBufferWriter interface { ... }

// Deprecated: use pkg/memory managed buffers
type LegacyBufferReader interface { ... }

// Deprecated: use pkg/memory managed buffers
type LegacyBuffer interface { ... }
```

### 4.3 Adapter Usage

```go
modernBuf := memory.NewBufferPool(1024).Get()
legacyBuf := transport.NewLegacyBuffer(modernBuf)
```

### 4.4 Migration Steps

1. **Locate Legacy Interfaces**: Search for `transport.LegacyBuffer*`.
2. **Replace with Modern Buffers**:
   - `LegacyBufferWriter` → `memory.BufferWriter`
   - `LegacyBufferReader` → `memory.BufferReader`
   - `LegacyBuffer`       → `memory.ManagedBuffer`
3. **Refactor Code**: Update method calls and error handling.
4. **Remove Adapter**: Drop `legacy/pkg/transport` after verifying no references.

**Example:**

```diff
- func process(buf transport.LegacyBuffer) error {
+ func process(buf memory.ManagedBuffer) error {
```

---

## 5. Best Practices

- **Plan Migration**: Define phases and verification tests.
- **Maintain Behavior**: Ensure identical error semantics and edge-case handling.
- **Incremental Removal**: After migration, remove legacy packages one at a time.
- **Document Changes**: Record replacements and deprecations in CHANGELOG.

---

## 6. Support & Deprecation

- **Maintenance Mode**: Legacy packages receive only critical fixes.
- **Removal Timeline**: Legacy code will be removed in the next major release.
- **Contact**: Marlon Costa (<marlon.costa@datacosmos.com.br>) for questions.
