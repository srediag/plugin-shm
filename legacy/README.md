# Legacy Plugin System (Deprecated)

This directory contains the legacy plugin system that is being phased out in favor of the new Plugin-SHM architecture. All functionality is being migrated to use the high-performance shared memory transport layer.

## Migration Notice

⚠️ **This package is deprecated and will be removed in future versions.**

Please migrate to the new Plugin-SHM system which offers:

- Improved performance through zero-copy shared memory
- Enhanced security features
- Better monitoring and governance
- Proper lifecycle management

## Migration Path

1. **Identify Legacy Components**
   - Plugin loading mechanisms
   - Direct IPC calls
   - Custom transport layers

2. **Replace With New APIs**

   ```go
   // Old way (deprecated)
   plugin, _ := legacy.Load("./plugin.so")
   
   // New way
   runtime := pluginshm.NewRuntime(config)
   plugin := runtime.LoadPlugin("plugin-name")
   ```

3. **Update Plugin Code**
   - Add required lifecycle hooks
   - Implement health checks
   - Update security manifests

See [Migration Guide](../docs/MIGRATION.md) for detailed steps.

## Legacy Features Being Migrated

| Feature | Migration Status | New Location |
|---------|-----------------|--------------|
| Plugin Loading | In Progress | `pkg/lifecycle` |
| IPC Transport | Complete | `pkg/shmipc-go` |
| Security Checks | In Progress | `pkg/security` |
| Metrics | Planned | `pkg/metrics` |

## Timeline

- **Q2 2024**: Feature freeze on legacy system
- **Q3 2024**: All new features in new architecture
- **Q4 2024**: Legacy system enters maintenance mode
- **Q2 2025**: Complete removal

## Support

For assistance with migration:

1. Review the [Migration Guide](../docs/MIGRATION.md)
2. Check [Security Guide](../docs/SECURITY.md) for new security features
3. Open an issue for migration-specific questions
