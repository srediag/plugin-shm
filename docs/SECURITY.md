# Security Guide

This document outlines the security features and best practices for Plugin-SHM.

## Security Architecture

Plugin-SHM implements a defense-in-depth approach with multiple security layers:

1. **Plugin Validation**
   - SHA256 checksum verification
   - Cosign signature validation
   - Version compatibility checks

2. **Runtime Isolation**
   - Process-level isolation
   - Memory space separation
   - Resource limits enforcement

3. **Access Control**
   - Fine-grained permissions
   - Capability-based security
   - Audit logging

## Plugin Signing

### Generating Keys

```bash
# Generate a keypair for signing plugins
cosign generate-key-pair

# Sign a plugin
cosign sign --key cosign.key ./plugins/my-plugin.so
```

### Configuring Signature Verification

```yaml
# config.yaml
security:
  signing:
    required: true
    public_key: /path/to/cosign.pub
    algorithms:
      - sha256
      - sha512
```

## Permission Model

### Available Permissions

| Permission | Description | Risk Level |
|------------|-------------|------------|
| shared_memory | Access shared memory segments | High |
| filesystem_read | Read from allowed paths | Medium |
| filesystem_write | Write to allowed paths | High |
| network_connect | Establish network connections | High |
| system_metrics | Read system metrics | Low |

### Configuring Permissions

```yaml
# plugin.yaml
permissions:
  allow:
    - shared_memory
    - filesystem_read:
        paths: ["/data", "/config"]
    - system_metrics
  deny:
    - network_connect
    - filesystem_write
```

## Memory Security

### Shared Memory Protection

1. **Segment Isolation**

   ```go
   // Configure memory isolation
   runtime.SetMemoryIsolation(pluginshm.IsolationConfig{
       EnableMlock: true,
       PreventSwap: true,
   })
   ```

2. **Access Controls**

   ```go
   // Set memory permissions
   runtime.SetMemoryPermissions(plugin, pluginshm.MemoryPerms{
       Read:  true,
       Write: false,
       Exec:  false,
   })
   ```

## Resource Limits

### Memory Limits

```yaml
# plugin.yaml
resources:
  memory:
    limit: 512MB
    reservation: 128MB
  cpu:
    limit: "1.0"
    reservation: "0.2"
```

### Rate Limiting

```go
// Configure rate limits
runtime.SetRateLimits(pluginshm.RateLimits{
    MaxRequestsPerSecond: 1000,
    MaxConcurrent: 100,
})
```

## Audit Logging

### Enable Audit Logging

```go
runtime, err := pluginshm.NewRuntime(pluginshm.Config{
    Audit: pluginshm.AuditConfig{
        Enable: true,
        Path: "/var/log/plugin-shm/audit.log",
        Level: pluginshm.AuditLevelDetailed,
    },
})
```

### Audit Events

| Event Type | Description | Severity |
|------------|-------------|----------|
| PLUGIN_LOAD | Plugin loading attempt | INFO |
| SIGNATURE_FAIL | Signature verification failed | ERROR |
| PERMISSION_DENIED | Permission check failed | WARNING |
| RESOURCE_LIMIT | Resource limit exceeded | WARNING |
| SECURITY_VIOLATION | Security policy violation | ERROR |

## Network Security

### TCP Transport Security

```go
// Configure TLS for TCP fallback
runtime.SetTransportSecurity(pluginshm.TLSConfig{
    Enable: true,
    Cert: "/path/to/cert.pem",
    Key: "/path/to/key.pem",
    MinVersion: tls.VersionTLS13,
})
```

## Best Practices

1. **Always Enable Signing**
   - Use cosign for plugin signing
   - Maintain secure key management
   - Regularly rotate signing keys

2. **Minimal Permissions**
   - Grant only required permissions
   - Use deny by default
   - Regular permission audits

3. **Resource Control**
   - Set appropriate limits
   - Monitor resource usage
   - Configure alerts

4. **Regular Updates**
   - Keep runtime updated
   - Update security policies
   - Review audit logs

5. **Incident Response**
   - Define security procedures
   - Monitor suspicious activity
   - Document incidents

## Security Checklist

- [ ] Plugin signing configured
- [ ] Permissions reviewed and minimal
- [ ] Resource limits set
- [ ] Audit logging enabled
- [ ] Network security configured
- [ ] Update process defined
- [ ] Incident response plan ready

## Reporting Security Issues

Please report security issues to <security@example.com> or through our bug bounty program.

DO NOT report security vulnerabilities through public GitHub issues.
