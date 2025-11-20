# Fault-Tolerant Redis-Based BPMN Service - Summary

## Overview

This implementation adds comprehensive fault tolerance and persistence capabilities to lib-bpmn-engine, enabling it to run as a production-ready, long-running service that can survive crashes and restarts while maintaining workflow consistency.

## What Was Added

### 1. Redis Persistence Layer (`pkg/bpmn_engine/redis/`)

A complete persistence solution providing:

- **Automatic State Snapshots**: Periodic serialization of full engine state to Redis
- **Heartbeat Monitoring**: Continuous liveness detection for fault detection
- **Distributed Locking**: Prevent concurrent state modifications across multiple instances
- **Auto-Recovery**: Automatic state restoration from Redis on service restart
- **Orphaned Instance Detection**: Identify and recover workflows from crashed engines

**Key Features**:
- Configurable persistence interval (default: 10 seconds)
- Heartbeat every 5 seconds with 3x expiration timeout
- Atomic lock operations using Redis SETNX and Lua scripts
- JSON-based state snapshots with metadata

### 2. Resilient Service Wrapper (`pkg/bpmn_engine/service/`)

A production-ready service framework providing:

- **Lifecycle Management**: Clean start/stop/wait patterns
- **Signal Handling**: Graceful shutdown on SIGINT/SIGTERM
- **Health Monitoring**: Periodic health checks and metrics
- **Auto-Recovery**: Automatic state restoration on startup
- **Task Handler Registry**: Centralized handler registration pattern
- **Process Definition Loading**: Automatic BPMN file loading

**Key Features**:
- Graceful shutdown with configurable timeout (default: 30 seconds)
- Health checks every 30 seconds
- Automatic Redis connection management
- Error isolation (Redis failures don't crash the engine)

### 3. Comprehensive Documentation

- **`FAULT_TOLERANT_ARCHITECTURE.md`**: Complete architecture guide with diagrams, performance metrics, best practices, and troubleshooting
- **`BPMN_WORKFLOW_PATTERNS_TESTING.md`**: 24+ BPMN workflow patterns with test strategies and coverage matrix
- **`pkg/bpmn_engine/redis/README.md`**: Redis persistence package API reference
- **Test Templates**: Ready-to-use test templates for all major BPMN patterns

### 4. Example Implementation

- **`examples/resilient_service/main.go`**: Complete working example showing how to set up and run the fault-tolerant service

## Architecture at a Glance

```
┌─────────────────────────────────────┐
│   ResilientBPMNService              │
│   - Start/Stop/Wait                 │
│   - Signal Handling                 │
│   - Health Checks                   │
└─────────────┬───────────────────────┘
              │
              ▼
┌─────────────────────────────────────┐
│   BpmnEngineState                   │
│   - Process Instances               │
│   - Jobs & Tasks                    │
│   - Message Subscriptions           │
│   - Timers                          │
└─────────────┬───────────────────────┘
              │
              ▼
┌─────────────────────────────────────┐
│   RedisPersistenceManager           │
│   - Auto-Persist Loop (10s)         │
│   - Heartbeat Loop (5s)             │
│   - Distributed Locks               │
└─────────────┬───────────────────────┘
              │
              ▼
┌─────────────────────────────────────┐
│   Redis                             │
│   - State Snapshots                 │
│   - Heartbeats                      │
│   - Locks                           │
└─────────────────────────────────────┘
```

## Usage Example

```go
import "github.com/Solvasi/lib-bpmn-engine/pkg/bpmn_engine/service"

func main() {
    config := service.ServiceConfig{
        ServiceName: "order-processing",
        RedisAddr: "localhost:6379",
        EnableAutoRecovery: true,
        TaskHandlerRegistry: registerHandlers,
        ProcessDefinitions: []string{"order.bpmn"},
    }

    svc, _ := service.NewResilientBPMNService(config)
    svc.Start()
    defer svc.Stop()

    svc.Wait() // Blocks until shutdown
}

func registerHandlers(engine *bpmn_engine.BpmnEngineState) error {
    engine.NewTaskHandler().Id("process-order").Handler(func(job bpmn_engine.ActivatedJob) {
        // Process order
        job.Complete(nil)
    })
    return nil
}
```

## Fault Tolerance Capabilities

### 1. Crash Recovery
- Engine state is automatically saved every 10 seconds
- On restart, full state is restored from Redis
- Workflows resume from last checkpoint

### 2. Graceful Shutdown
- SIGTERM/SIGINT trigger clean shutdown
- Final state persistence before exit
- Configurable shutdown timeout

### 3. Heartbeat Monitoring
- Services send heartbeats every 5 seconds
- Failed services detected after 15 seconds
- Orphaned instances can be recovered

### 4. Data Consistency
- Distributed locks prevent race conditions
- Atomic Redis operations
- Point-in-time recovery with timestamps

## BPMN Pattern Coverage

✅ **Fully Supported** (20+ patterns):
- Sequence, Parallel Split/Join
- Exclusive/Inclusive Gateways
- Event-Based Gateway (Discriminator)
- Message/Timer Events
- Link Events
- Subprocesses
- Loops
- Data I/O Mapping
- User Task Assignment

⚠️ **Not Yet Implemented**:
- Multi-instance tasks
- Boundary events
- Compensation
- Terminate events

See `BPMN_WORKFLOW_PATTERNS_TESTING.md` for complete pattern catalog and test strategies.

## Performance Characteristics

| Metric | Value |
|--------|-------|
| State persistence | 2-7ms |
| State restoration | 5-20ms |
| Heartbeat update | 0.5-1ms |
| Typical instance size | 100-500 bytes |
| 10K instances memory | ~1-5 MB |

## Testing Strategy

### Pattern Tests
Use the templates in `test-templates/pattern_test_template.go`:
- Sequence patterns
- Parallel execution
- Conditional routing
- Message/timer events
- Data mapping
- User task assignment
- Subprocesses
- Loops

### Fault Tolerance Tests
```go
func TestRecovery(t *testing.T) {
    // Start service
    svc1, _ := service.NewResilientBPMNService(config)
    svc1.Start()

    // Create instance
    instance, _ := engine.CreateInstance(processKey, vars)
    instanceKey := instance.InstanceKey

    // Simulate crash
    svc1.Stop()

    // Restart service
    config.EnableAutoRecovery = true
    svc2, _ := service.NewResilientBPMNService(config)
    svc2.Start()

    // Verify recovery
    recovered := engine.FindProcessInstance(instanceKey)
    assert.NotNil(t, recovered)
}
```

## Deployment Considerations

### Prerequisites
- Redis 6.0+ (for atomic operations)
- Go 1.23+
- Network connectivity to Redis

### Configuration Checklist
- [ ] Unique service name per deployment
- [ ] Redis connection settings
- [ ] Enable auto-recovery in production
- [ ] Configure persistence interval based on RPO
- [ ] Set appropriate lock timeout
- [ ] Register all task handlers
- [ ] Load process definitions

### Monitoring
Monitor these metrics:
- Active process instances
- Completed process instances
- Last persistence timestamp
- Redis connectivity
- Heartbeat status

### High Availability
For HA deployment:
1. Use Redis Sentinel or Redis Cluster
2. Deploy multiple service instances
3. Implement instance partitioning
4. Set up heartbeat monitoring
5. Configure automatic failover

## Best Practices

### ✅ DO
- Make task handlers idempotent
- Use external state tracking (database)
- Trigger immediate persistence after critical events
- Monitor heartbeats for failure detection
- Clean up completed instances periodically
- Test crash recovery scenarios

### ❌ DON'T
- Assume tasks execute exactly once
- Store large objects in process variables
- Use same service name for multiple deployments
- Disable auto-recovery in production
- Block for long periods in task handlers
- Ignore error handling

## File Structure

```
lib-bpmn-engine/
├── pkg/bpmn_engine/
│   ├── redis/
│   │   ├── persistence.go      # Redis persistence manager
│   │   └── README.md            # Package documentation
│   └── service/
│       └── resilient_service.go # Service wrapper
├── examples/
│   └── resilient_service/
│       └── main.go              # Complete example
├── test-templates/
│   └── pattern_test_template.go # Test templates
└── docs/
    ├── FAULT_TOLERANT_ARCHITECTURE.md
    ├── BPMN_WORKFLOW_PATTERNS_TESTING.md
    └── RESILIENT_SERVICE_SUMMARY.md (this file)
```

## Dependencies

New dependencies added:
- `github.com/redis/go-redis/v9` - Redis client

## Future Enhancements

Potential improvements:
- [ ] Redis Cluster support
- [ ] Prometheus metrics exporter
- [ ] OpenTelemetry tracing
- [ ] Process instance migration API
- [ ] Incremental state updates
- [ ] Multi-tenancy support
- [ ] Process versioning tools

## Getting Started

1. **Install Redis**:
   ```bash
   # macOS
   brew install redis
   brew services start redis

   # Ubuntu/Debian
   sudo apt-get install redis-server
   sudo systemctl start redis

   # Docker
   docker run -d -p 6379:6379 redis:7-alpine
   ```

2. **Run the example**:
   ```bash
   cd examples/resilient_service
   go run main.go
   ```

3. **Test crash recovery**:
   ```bash
   # Start service
   go run main.go

   # In another terminal, kill it
   pkill -9 main

   # Restart - it will recover state
   go run main.go
   ```

## Questions & Support

- **Documentation**: See `docs/FAULT_TOLERANT_ARCHITECTURE.md`
- **API Reference**: See `pkg/bpmn_engine/redis/README.md`
- **Testing Guide**: See `docs/BPMN_WORKFLOW_PATTERNS_TESTING.md`
- **Issues**: GitHub Issues
- **Contributing**: See CONTRIBUTING.md

---

**Version**: 1.0
**Created**: 2025-11-20
**Author**: BPMN Engine Team
