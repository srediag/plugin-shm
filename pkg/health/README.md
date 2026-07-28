# Health Package

This package provides health checking and monitoring capabilities for Plugin-SHM, ensuring plugin and system reliability.

## Features

- Plugin health monitoring
- Resource usage tracking
- Performance metrics
- Alert generation
- Status reporting

## Core Components

### HealthChecker

```go
// Core health checking interface
type HealthChecker interface {
    Check(context.Context) error
    Status() Status
    LastCheck() time.Time
    AddCheck(string, CheckFunc) error
}
```

### ResourceMonitor

```go
// Monitors system resources
type ResourceMonitor interface {
    GetResourceUsage(plugin string) (*ResourceUsage, error)
    SetResourceLimits(plugin string, limits ResourceLimits) error
    Alert(condition AlertCondition) error
}
```

### MetricsCollector

```go
// Collects performance metrics
type MetricsCollector interface {
    RecordLatency(method string, duration time.Duration)
    RecordError(method string, err error)
    GetMetrics() []Metric
}
```

## Usage

### Basic Health Setup

```go
import "github.com/srediag/plugin-shm/pkg/health"

monitor := health.NewMonitor(health.Config{
    CheckInterval: 5 * time.Second,
    Timeout: 1 * time.Second,
})

// Add plugin health check
monitor.AddCheck("my-plugin", func(ctx context.Context) error {
    return plugin.HealthCheck(ctx)
})
```

### Resource Monitoring

```go
// Monitor plugin resources
monitor := health.NewResourceMonitor(health.ResourceConfig{
    MemoryLimit: "512MB",
    CPULimit: 1.0,
})

// Set plugin limits
monitor.SetLimits("my-plugin", health.ResourceLimits{
    Memory: "256MB",
    CPU: 0.5,
})

// Get current usage
usage, err := monitor.GetUsage("my-plugin")
if err != nil {
    log.Error("Failed to get resource usage:", err)
}
```

## Health Status

| Status | Description |
|--------|-------------|
| HEALTHY | All checks passing |
| DEGRADED | Some checks failing |
| UNHEALTHY | Critical checks failing |
| UNKNOWN | Status cannot be determined |

## Configuration

### Health Check Policy

```yaml
# health.yaml
checks:
  interval: 5s
  timeout: 1s
  retries: 3

resources:
  memory:
    limit: 512MB
    warning: 80%
  cpu:
    limit: 1.0
    warning: 90%

alerts:
  endpoints:
    - type: webhook
      url: http://alerts.example.com
    - type: email
      address: ops@example.com
```

## Best Practices

1. **Health Checks**
   - Fast execution
   - Meaningful checks
   - Proper timeouts
   - Graceful degradation

2. **Resource Monitoring**
   - Set appropriate limits
   - Monitor trends
   - Alert on thresholds
   - Track historical data

3. **Performance**
   - Minimize overhead
   - Batch metrics
   - Efficient storage
   - Regular cleanup

4. **Alerting**
   - Clear conditions
   - Avoid alert fatigue
   - Proper escalation
   - Context in alerts

## Integration

### With Prometheus

```go
metrics := health.NewPrometheusCollector()
prometheus.MustRegister(metrics)
```

### With Alert Manager

```go
alerter := health.NewAlerter(health.AlertConfig{
    Endpoint: "http://alertmanager:9093",
})

monitor.SetAlertCallback(func(alert health.Alert) {
    alerter.Send(alert)
})
```

## Metrics

### Standard Metrics

```go
const (
    MetricPluginHealth = "plugin_health_status"
    MetricMemoryUsage = "plugin_memory_bytes"
    MetricCPUUsage = "plugin_cpu_percent"
    MetricLatency = "plugin_operation_latency"
)
```

### Custom Metrics

```go
// Add custom metric
metrics.AddGauge("my_plugin_widgets", func() float64 {
    return plugin.GetWidgetCount()
})
```

## Error Handling

```go
import "github.com/srediag/plugin-shm/pkg/health/errors"

switch err := err.(type) {
case *errors.HealthCheckError:
    // Handle health check failure
case *errors.ResourceLimitError:
    // Handle resource limit exceeded
case *errors.MonitoringError:
    // Handle monitoring system error
}
```

## Contributing

When contributing to this package:

1. Keep checks lightweight
2. Add comprehensive tests
3. Document metrics
4. Consider scalability

See [CONTRIBUTING.md](../../CONTRIBUTING.md) for details.
