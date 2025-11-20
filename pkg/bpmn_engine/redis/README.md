# Redis Persistence Package

This package provides Redis-based state persistence and fault tolerance for the lib-bpmn-engine.

## Features

- **Automatic State Persistence**: Periodic snapshots of engine state to Redis
- **Heartbeat Monitoring**: Liveness detection for fault tolerance
- **Distributed Locking**: Prevent concurrent state modifications
- **Auto-Recovery**: Restore engine state from Redis on startup
- **Orphaned Instance Detection**: Identify and recover from crashed engines

## Quick Start

```go
package main

import (
    "log"

    "github.com/Solvasi/lib-bpmn-engine/pkg/bpmn_engine"
    "github.com/Solvasi/lib-bpmn-engine/pkg/bpmn_engine/redis"
    goredis "github.com/redis/go-redis/v9"
)

func main() {
    // Create Redis client
    redisClient := goredis.NewClient(&goredis.Options{
        Addr: "localhost:6379",
    })

    // Create BPMN engine
    engine := bpmn_engine.New()

    // Setup persistence manager
    config := redis.RedisPersistenceConfig{
        RedisClient:       redisClient,
        EngineName:        "my-engine",
        EnableAutoRecovery: true,
    }

    manager, err := redis.NewRedisPersistenceManager(&engine, config)
    if err != nil {
        log.Fatal(err)
    }

    // Start persistence (also restores state if available)
    if err := manager.Start(); err != nil {
        log.Fatal(err)
    }

    defer manager.Stop()

    // Use engine as normal
    // State is automatically persisted every 10 seconds
}
```

## Configuration

### RedisPersistenceConfig

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `RedisClient` | `*redis.Client` | required | Redis client instance |
| `EngineName` | `string` | required | Unique identifier for this engine |
| `HeartbeatInterval` | `time.Duration` | 5s | How often to send heartbeats |
| `LockTimeout` | `time.Duration` | 30s | Distributed lock timeout |
| `StatePersistenceInterval` | `time.Duration` | 10s | Auto-persist interval |
| `EnableAutoRecovery` | `bool` | false | Restore state on startup |

### Example: Custom Configuration

```go
config := redis.RedisPersistenceConfig{
    RedisClient:       redisClient,
    EngineName:        "production-engine",
    HeartbeatInterval: 3 * time.Second,  // More frequent heartbeats
    LockTimeout:       60 * time.Second, // Longer lock timeout
    StatePersistenceInterval: 5 * time.Second,  // More frequent persistence
    EnableAutoRecovery: true,
}
```

## Redis Keys

The package uses the following Redis key structure:

- `bpmn:engine:state:<engine-name>` - Full engine state snapshot
- `bpmn:engine:heartbeat:<engine-name>` - Heartbeat timestamp and metadata
- `bpmn:engine:lock:<engine-name>:<lock-name>` - Distributed locks
- `bpmn:engine:instance:<engine-name>:<instance-id>` - Individual process instances (optional)

## API Reference

### NewRedisPersistenceManager

```go
func NewRedisPersistenceManager(
    engine *bpmn_engine.BpmnEngineState,
    config RedisPersistenceConfig,
) (*RedisPersistenceManager, error)
```

Creates a new persistence manager.

### Start

```go
func (pm *RedisPersistenceManager) Start() error
```

Starts persistence manager background tasks:
- Heartbeat loop
- Auto-persist loop
- State restoration (if `EnableAutoRecovery` is true)

### Stop

```go
func (pm *RedisPersistenceManager) Stop() error
```

Gracefully stops the persistence manager:
- Performs final state persistence
- Removes heartbeat from Redis
- Cancels background tasks

### PersistState

```go
func (pm *RedisPersistenceManager) PersistState() error
```

Manually persists the current engine state to Redis.

### RestoreState

```go
func (pm *RedisPersistenceManager) RestoreState() error
```

Restores engine state from Redis.

### TriggerPersist

```go
func (pm *RedisPersistenceManager) TriggerPersist()
```

Requests immediate state persistence (non-blocking).

### PersistProcessInstance

```go
func (pm *RedisPersistenceManager) PersistProcessInstance(instanceKey int64) error
```

Persists a single process instance (for granular persistence).

## Fault Tolerance

### Crash Recovery

If an engine crashes, the state is preserved in Redis:

```go
// On restart
config.EnableAutoRecovery = true
manager, _ := redis.NewRedisPersistenceManager(&engine, config)
manager.Start() // Automatically restores state
```

### Heartbeat Monitoring

Engines send periodic heartbeats to indicate they're alive:

```go
// Heartbeat automatically includes:
type Heartbeat struct {
    EngineName    string
    LastHeartbeat time.Time
    ProcessCount  int
}
```

### Orphaned Instance Detection

Detect and recover instances from crashed engines:

```go
import (
    "context"
    "github.com/Solvasi/lib-bpmn-engine/pkg/bpmn_engine/redis"
)

ctx := context.Background()
orphanedEngines, err := redis.RecoverOrphanedInstances(ctx, redisClient)
for _, engineName := range orphanedEngines {
    log.Printf("Found orphaned engine: %s", engineName)
    // Take appropriate recovery action
}
```

### Distributed Locking

Prevent race conditions during state modifications:

```go
// Locks are automatically acquired during:
// - State persistence
// - State restoration

// Locks use atomic Redis operations:
// - SETNX for acquisition
// - Lua script for safe release
```

## State Format

### StateSnapshot

```go
type StateSnapshot struct {
    Version    int       // Serialization version
    Timestamp  time.Time // When state was captured
    EngineName string    // Engine identifier
    StateData  []byte    // Serialized engine state
}
```

Stored as JSON in Redis:

```json
{
  "version": 1,
  "timestamp": "2025-11-20T10:30:00Z",
  "engine_name": "my-engine",
  "state_data": "<base64-encoded-state>"
}
```

## Performance

### Benchmarks

| Operation | Duration | Notes |
|-----------|----------|-------|
| Marshal state | 1-5ms | Depends on state size |
| Persist to Redis | 0.5-2ms | Local Redis |
| Restore state | 5-20ms | Depends on state size |
| Heartbeat update | 0.5-1ms | Lightweight operation |

### Memory Usage

- Snapshot storage: Same as in-memory size (JSON serialized)
- Typical instance: ~100-500 bytes
- 10,000 instances: ~1-5 MB

### Optimization Tips

1. **Increase persistence interval** for high-throughput scenarios
2. **Clean up completed instances** to reduce state size
3. **Use process instance partitioning** for very large deployments
4. **Monitor Redis memory usage** and configure eviction policies

## Error Handling

The persistence manager handles errors gracefully:

- **Redis connection failures**: Logged but don't crash the engine
- **Lock acquisition failures**: Operation is retried
- **State corruption**: Returns error, engine state unchanged

Example error handling:

```go
if err := manager.PersistState(); err != nil {
    log.Printf("Failed to persist state: %v", err)
    // Engine continues to operate with in-memory state
    // Persistence will be retried on next cycle
}
```

## Integration with ResilientBPMNService

For production use, combine with the service wrapper:

```go
import "github.com/Solvasi/lib-bpmn-engine/pkg/bpmn_engine/service"

config := service.ServiceConfig{
    ServiceName: "my-service",
    RedisAddr: "localhost:6379",
    EnableAutoRecovery: true,
}

svc, _ := service.NewResilientBPMNService(config)
svc.Start()
defer svc.Stop()

// Persistence is handled automatically
```

## Testing

### Unit Tests

```go
func TestPersistence(t *testing.T) {
    // Setup mock Redis or use miniredis
    redisClient := miniredis.RunT(t)

    engine := bpmn_engine.New()
    config := redis.RedisPersistenceConfig{
        RedisClient: redisClient,
        EngineName: "test-engine",
    }

    manager, err := redis.NewRedisPersistenceManager(&engine, config)
    assert.NoError(t, err)

    err = manager.PersistState()
    assert.NoError(t, err)

    err = manager.RestoreState()
    assert.NoError(t, err)
}
```

### Integration Tests

```go
func TestRecovery(t *testing.T) {
    // Start engine, create instance
    engine1 := bpmn_engine.New()
    manager1, _ := redis.NewRedisPersistenceManager(&engine1, config)
    manager1.Start()

    instance, _ := engine1.CreateAndRunInstance(processKey, vars)
    instanceKey := instance.InstanceKey

    manager1.Stop() // Simulate crash

    // Restart with new engine
    engine2 := bpmn_engine.New()
    config.EnableAutoRecovery = true
    manager2, _ := redis.NewRedisPersistenceManager(&engine2, config)
    manager2.Start()

    // Verify recovery
    recovered := engine2.FindProcessInstance(instanceKey)
    assert.NotNil(t, recovered)
    assert.Equal(t, instanceKey, recovered.InstanceKey)
}
```

## Troubleshooting

### State not persisting

```bash
# Check Redis connectivity
redis-cli ping

# Check if state key exists
redis-cli GET bpmn:engine:state:my-engine

# Check Redis logs
redis-cli MONITOR
```

### Heartbeat not updating

```bash
# Check heartbeat key
redis-cli GET bpmn:engine:heartbeat:my-engine

# Check TTL
redis-cli TTL bpmn:engine:heartbeat:my-engine
```

### Lock contention

```bash
# Check active locks
redis-cli KEYS bpmn:engine:lock:*

# Delete stuck lock (use with caution)
redis-cli DEL bpmn:engine:lock:my-engine:persist
```

## Dependencies

- `github.com/redis/go-redis/v9` - Redis client

## License

Same as lib-bpmn-engine

## Contributing

See main project CONTRIBUTING.md

---

**Version**: 1.0
**Last Updated**: 2025-11-20
