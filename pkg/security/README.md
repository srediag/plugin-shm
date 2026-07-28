# Security Package

This package provides the security layer for Plugin-SHM, implementing plugin validation, signing, and permission management.

## Features

- Plugin signature verification using cosign
- SHA256/SHA512 checksum validation
- Permission-based access control
- Resource isolation
- Security event auditing

## Core Components

### Validator

```go
// Validates plugin binaries and signatures
type Validator interface {
    ValidatePlugin(path string) error
    VerifySignature(path string, key []byte) error
    ValidateChecksum(path string, expected string) error
}
```

### PermissionManager

```go
// Manages plugin permissions
type PermissionManager interface {
    Check(plugin string, action string) error
    Grant(plugin string, action string) error
    Revoke(plugin string, action string) error
    List(plugin string) []Permission
}
```

### IsolationManager

```go
// Manages plugin isolation
type IsolationManager interface {
    SetupIsolation(plugin string) error
    CleanupIsolation(plugin string) error
    GetResourceLimits(plugin string) ResourceLimits
}
```

## Usage

### Basic Security Setup

```go
import "github.com/srediag/plugin-shm/pkg/security"

config := security.Config{
    SignatureValidation: true,
    PublicKey: "/path/to/cosign.pub",
    Permissions: []string{
        "shared_memory",
        "filesystem_read",
    },
}

manager := security.NewManager(config)
```

### Plugin Validation

```go
// Validate plugin before loading
if err := manager.ValidatePlugin("./plugins/my-plugin.so"); err != nil {
    log.Fatal("Plugin validation failed:", err)
}
```

### Permission Management

```go
// Check permission
if err := manager.CheckPermission("my-plugin", "shared_memory"); err != nil {
    log.Fatal("Permission denied:", err)
}

// Grant permission
if err := manager.GrantPermission("my-plugin", "filesystem_read", "/data"); err != nil {
    log.Fatal("Failed to grant permission:", err)
}
```

## Configuration

### Plugin Manifest

```yaml
# plugin.yaml
security:
  signatures:
    - algorithm: sha256
      value: "..."
  permissions:
    required:
      - shared_memory
      - filesystem_read:
          paths: ["/data"]
    optional:
      - metrics_read
```

### Security Policy

```yaml
# security.yaml
validation:
  required: true
  algorithms:
    - sha256
    - sha512
  cosign:
    enabled: true
    key: /path/to/cosign.pub

permissions:
  default_deny: true
  allowed_actions:
    - shared_memory
    - filesystem_read
    - metrics_read
```

## Best Practices

1. **Always Enable Validation**
   - Use signature verification
   - Enable checksum validation
   - Keep public keys secure

2. **Minimal Permissions**
   - Grant only required permissions
   - Use path restrictions
   - Regular permission audits

3. **Resource Isolation**
   - Set memory limits
   - Configure CPU quotas
   - Restrict file access

4. **Security Events**
   - Log validation failures
   - Track permission changes
   - Monitor resource usage

## Integration

### With Audit System

```go
security.SetAuditCallback(func(event SecurityEvent) {
    audit.Log(event)
})
```

### With Health Checks

```go
health.AddCheck("security", func() error {
    return security.ValidateSystem()
})
```

## Error Handling

```go
import "github.com/srediag/plugin-shm/pkg/security/errors"

switch err := err.(type) {
case *errors.ValidationError:
    // Handle validation failure
case *errors.PermissionError:
    // Handle permission denied
case *errors.IsolationError:
    // Handle isolation failure
}
```

## Contributing

When contributing to this package:

1. Follow security best practices
2. Add comprehensive tests
3. Document security implications
4. Consider backward compatibility

See [SECURITY.md](../../docs/SECURITY.md) for more details.
