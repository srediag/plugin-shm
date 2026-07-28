# Audit Package

This package provides comprehensive audit logging and governance features for Plugin-SHM, tracking all plugin operations and security events.

## Features

- Structured audit logging
- Security event tracking
- Compliance reporting
- Performance metrics
- Log rotation and archival

## Core Components

### AuditLogger

```go
// Core audit logging interface
type AuditLogger interface {
    Log(event AuditEvent) error
    Query(filter AuditFilter) ([]AuditEvent, error)
    Export(format ExportFormat) ([]byte, error)
}
```

### EventTracker

```go
// Tracks and correlates events
type EventTracker interface {
    TrackEvent(event AuditEvent) error
    GetEventChain(id string) ([]AuditEvent, error)
    GetStats() EventStats
}
```

### ComplianceReporter

```go
// Generates compliance reports
type ComplianceReporter interface {
    GenerateReport(period TimePeriod) (*Report, error)
    ValidateCompliance() (*ComplianceStatus, error)
    ExportFindings() ([]Finding, error)
}
```

## Usage

### Basic Audit Setup

```go
import "github.com/srediag/plugin-shm/pkg/audit"

config := audit.Config{
    LogPath: "/var/log/plugin-shm/audit.log",
    Level: audit.LevelDetailed,
    Rotation: &audit.RotationConfig{
        MaxSize: 100, // MB
        MaxAge: 30,   // days
    },
}

logger := audit.NewLogger(config)
```

### Event Logging

```go
// Log a plugin event
event := audit.Event{
    Type: audit.PluginLoad,
    Plugin: "my-plugin",
    User: "system",
    Status: audit.Success,
    Details: map[string]interface{}{
        "version": "1.0.0",
        "checksum": "sha256:...",
    },
}

if err := logger.Log(event); err != nil {
    log.Error("Failed to log audit event:", err)
}
```

### Compliance Reporting

```go
reporter := audit.NewReporter(audit.ReporterConfig{
    Standards: []string{"SOC2", "ISO27001"},
})

report, err := reporter.GenerateReport(audit.LastMonth)
if err != nil {
    log.Error("Failed to generate report:", err)
}
```

## Event Types

| Event Type | Description | Severity |
|------------|-------------|----------|
| PLUGIN_LOAD | Plugin loading attempt | INFO |
| PLUGIN_UNLOAD | Plugin unloading | INFO |
| SIGNATURE_FAIL | Signature verification failed | ERROR |
| PERMISSION_DENIED | Permission check failed | WARNING |
| RESOURCE_LIMIT | Resource limit exceeded | WARNING |
| SECURITY_VIOLATION | Security policy violation | ERROR |

## Configuration

### Audit Policy

```yaml
# audit.yaml
logging:
  level: detailed
  path: /var/log/plugin-shm/audit.log
  rotation:
    max_size: 100  # MB
    max_age: 30    # days
    max_backups: 5

events:
  include:
    - plugin_lifecycle
    - security
    - performance
  exclude:
    - debug

compliance:
  standards:
    - SOC2
    - ISO27001
  reports:
    schedule: monthly
    format: pdf
```

## Best Practices

1. **Event Logging**
   - Use structured logging
   - Include context
   - Proper severity levels
   - Consistent formatting

2. **Data Retention**
   - Configure log rotation
   - Archive old logs
   - Compress backups
   - Secure storage

3. **Compliance**
   - Regular reporting
   - Evidence collection
   - Policy validation
   - Audit trails

4. **Performance**
   - Async logging
   - Buffer events
   - Batch processing
   - Resource limits

## Integration

### With Security System

```go
security.SetAuditCallback(func(event SecurityEvent) {
    audit.LogSecurityEvent(event)
})
```

### With Metrics

```go
metrics.RegisterAuditMetrics(audit.GetMetrics())
```

## Query Interface

```go
// Query audit logs
events, err := logger.Query(audit.Filter{
    StartTime: time.Now().Add(-24 * time.Hour),
    EndTime:   time.Now(),
    Types:     []string{"PLUGIN_LOAD", "SECURITY_VIOLATION"},
    Plugin:    "my-plugin",
})
```

## Contributing

When contributing to this package:

1. Maintain audit integrity
2. Consider compliance requirements
3. Add comprehensive tests
4. Document event types

See [CONTRIBUTING.md](../../CONTRIBUTING.md) for details.
