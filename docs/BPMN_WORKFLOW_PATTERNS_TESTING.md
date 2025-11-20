# BPMN Workflow Patterns - Comprehensive Testing Guide

This document provides a comprehensive guide for testing all BPMN workflow patterns in the lib-bpmn-engine.
Based on the Workflow Patterns framework (http://www.workflowpatterns.com/), this guide covers control-flow,
data, and resource patterns commonly used in business processes.

## Table of Contents

- [Control-Flow Patterns](#control-flow-patterns)
  - [Basic Control Flow](#basic-control-flow)
  - [Advanced Branching and Synchronization](#advanced-branching-and-synchronization)
  - [Structural Patterns](#structural-patterns)
  - [State-Based Patterns](#state-based-patterns)
  - [Cancellation and Force Completion](#cancellation-and-force-completion)
- [Data Patterns](#data-patterns)
- [Resource Patterns](#resource-patterns)
- [Testing Strategy](#testing-strategy)
- [Pattern Coverage Matrix](#pattern-coverage-matrix)

---

## Control-Flow Patterns

### Basic Control Flow

#### 1. Sequence (WCP-1)
**Description**: Activities are executed in sequential order.

**BPMN Elements**: Start Event → Task → Task → End Event

**Test Case**:
```
Test: sequence_pattern
Given: A process with Task A → Task B → Task C
When: Process starts
Then: Tasks execute in order A, B, C
And: Process completes successfully
```

**Existing Test**: `test-cases/simple_task.bpmn`

---

#### 2. Parallel Split (WCP-2)
**Description**: A point where a single thread of control splits into multiple parallel threads.

**BPMN Elements**: Parallel Gateway (fork)

**Test Case**:
```
Test: parallel_split_pattern
Given: A process with Parallel Gateway splitting to Task A and Task B
When: Gateway is reached
Then: Both tasks A and B are activated simultaneously
And: Both tasks execute in parallel
```

**Existing Test**: `test-cases/parallel-gateway-flow.bpmn`

---

#### 3. Synchronization (WCP-3)
**Description**: Multiple parallel threads converge into a single thread.

**BPMN Elements**: Parallel Gateway (join)

**Test Case**:
```
Test: synchronization_pattern
Given: A process with parallel tasks converging at a Parallel Gateway
When: Both parallel tasks complete
Then: Gateway allows process to continue
When: Only one task completes
Then: Gateway waits for the second task
```

**Existing Test**: `test-cases/fork-controlled-parallel-join.bpmn`

---

#### 4. Exclusive Choice (WCP-4)
**Description**: A point where one of several branches is chosen based on a condition.

**BPMN Elements**: Exclusive Gateway (XOR split)

**Test Case**:
```
Test: exclusive_choice_pattern
Given: A process with Exclusive Gateway with conditions
  - If amount > 1000 → Manager Approval
  - Else → Auto Approve
When: amount = 500
Then: Only "Auto Approve" path is taken
When: amount = 1500
Then: Only "Manager Approval" path is taken
```

**Existing Test**: `test-cases/exclusive-gateway-with-condition.bpmn`

---

#### 5. Simple Merge (WCP-5)
**Description**: Multiple branches reconverge without synchronization.

**BPMN Elements**: Exclusive Gateway (XOR join)

**Test Case**:
```
Test: simple_merge_pattern
Given: Multiple exclusive paths converging at XOR gateway
When: Any single path completes
Then: Process continues immediately without waiting
And: Other paths are not activated
```

**Existing Test**: `test-cases/fork-controlled-exclusive-join.bpmn`

---

### Advanced Branching and Synchronization

#### 6. Multi-Choice (WCP-6)
**Description**: Select multiple branches based on conditions (1 to N).

**BPMN Elements**: Inclusive Gateway (OR split)

**Test Case**:
```
Test: multi_choice_pattern
Given: Inclusive Gateway with conditions:
  - urgentOrder = true → Express Shipping
  - internationalOrder = true → Customs Clearance
  - giftWrap = true → Gift Wrapping
When: urgentOrder = true AND giftWrap = true
Then: Both "Express Shipping" and "Gift Wrapping" paths execute
When: All conditions false
Then: Default path executes
```

**Existing Test**: `test-cases/inclusive-gateway-with-condition.bpmn`

---

#### 7. Structured Synchronizing Merge (WCP-7)
**Description**: Convergence of multiple branches with synchronization only for active paths.

**BPMN Elements**: Inclusive Gateway (OR join)

**Test Case**:
```
Test: structured_sync_merge_pattern
Given: Inclusive Gateway join after OR split
When: 2 out of 3 paths were activated
Then: Gateway waits for both paths to complete
And: Does not wait for non-activated path
When: Both active paths complete
Then: Process continues
```

**Existing Test**: `test-cases/inclusive-gateway-multiple-tasks.bpmn`

---

#### 8. Multi-Merge (WCP-8)
**Description**: Convergence point that activates for each incoming branch.

**BPMN Elements**: Multiple incoming sequence flows (without gateway)

**Test Case**:
```
Test: multi_merge_pattern
Given: Multiple paths converging at a task without a gateway
When: Parallel paths A and B both complete
Then: Following task is activated twice (once per path)
```

**Existing Test**: `test-cases/fork-uncontrolled-join.bpmn`

---

#### 9. Structured Discriminator (WCP-9)
**Description**: Wait for the first branch to complete, then continue.

**BPMN Elements**: Event-Based Gateway

**Test Case**:
```
Test: discriminator_pattern
Given: Event-Based Gateway waiting for Message A or Timer B
When: Message A arrives first
Then: Process continues on Message A path
And: Timer B is cancelled
When: Timer B fires first
Then: Process continues on Timer B path
And: Message subscription is withdrawn
```

**Existing Test**: `test-cases/message-EventBasedGateway.bpmn`

---

### Structural Patterns

#### 10. Arbitrary Cycles (WCP-10)
**Description**: Loop back to a previous point in the process.

**BPMN Elements**: Sequence Flow looping back

**Test Case**:
```
Test: arbitrary_cycles_pattern
Given: A process with loop: Task A → Gateway → Task B → (loop back to Gateway)
When: counter < 3
Then: Process loops back to Gateway
When: counter >= 3
Then: Process exits loop and continues
```

**Existing Test**: `test-cases/simple-count-loop.bpmn`

---

#### 11. Implicit Termination (WCP-11)
**Description**: Process terminates when there are no more active activities.

**BPMN Elements**: End Event (implicit)

**Test Case**:
```
Test: implicit_termination_pattern
Given: A process without explicit End Event
When: All activities complete
Then: Process terminates automatically
And: All resources are released
```

**Testing**: Most processes in `test-cases/` directory

---

#### 12. Multiple Instances Without Synchronization (WCP-12)
**Description**: Create multiple instances of an activity without waiting for completion.

**BPMN Elements**: Multi-Instance Task (parallel, no wait)

**Test Case**:
```
Test: multi_instance_no_sync_pattern
Given: Multi-instance task processing 5 items
When: Task instances are created
Then: All 5 instances execute in parallel
And: Process continues without waiting for completion
```

**Status**: ⚠️ **NOT YET IMPLEMENTED** - Requires multi-instance support

---

### State-Based Patterns

#### 13. Deferred Choice (WCP-16)
**Description**: The choice between branches is made by the environment (external event).

**BPMN Elements**: Event-Based Gateway with Message/Timer Events

**Test Case**:
```
Test: deferred_choice_pattern
Given: Event-Based Gateway with:
  - Customer Response Message
  - 2-day Timeout Timer
When: Customer responds within 2 days
Then: Customer Response path is taken
And: Timer is cancelled
When: No response after 2 days
Then: Timeout path is taken
And: Message subscription is withdrawn
```

**Existing Test**: `test-cases/message-EventBasedGateway.bpmn`

---

#### 14. Interleaved Parallel Routing (WCP-17)
**Description**: Parallel activities that must execute in mutual exclusion.

**BPMN Elements**: Complex patterns with message coordination

**Test Case**:
```
Test: interleaved_parallel_routing_pattern
Given: Tasks A and B must both execute but not simultaneously
When: Task A starts
Then: Task B must wait
When: Task A completes
Then: Task B can start
```

**Status**: ⚠️ Requires custom implementation with message coordination

---

### Cancellation and Force Completion

#### 15. Cancel Activity (WCP-19)
**Description**: Cancel a specific activity instance.

**BPMN Elements**: Boundary Error Event, Message Events

**Test Case**:
```
Test: cancel_activity_pattern
Given: A task with boundary error event
When: Error is thrown
Then: Task is cancelled
And: Error flow is taken
```

**Status**: ⚠️ **NOT YET IMPLEMENTED** - Requires boundary event support

---

#### 16. Cancel Case (WCP-20)
**Description**: Cancel the entire process instance.

**BPMN Elements**: Terminate End Event

**Test Case**:
```
Test: cancel_case_pattern
Given: A process with Terminate End Event
When: Terminate event is reached
Then: Entire process instance is cancelled
And: All active tasks are terminated
And: All subscriptions are withdrawn
```

**Status**: ⚠️ **NOT YET IMPLEMENTED** - Requires terminate event support

---

## Data Patterns

### 17. Task Data - Input/Output Mapping
**Description**: Map data from process context to task and back.

**BPMN Elements**: Input/Output Data Mapping

**Test Case**:
```
Test: task_data_io_pattern
Given: Task with input mapping: taskVar = processVar * 2
And: Output mapping: processResult = taskResult
When: processVar = 10
Then: taskVar = 20
When: Task sets taskResult = 30
Then: processResult = 30
```

**Existing Test**: `test-cases/service-task-input-output.bpmn`

---

### 18. Variable Scoping
**Description**: Variables have hierarchical scope (process, subprocess, task).

**BPMN Elements**: Subprocess with local variables

**Test Case**:
```
Test: variable_scoping_pattern
Given: Process variable "customer" = "John"
And: Subprocess with local variable "temp" = "processing"
When: Inside subprocess
Then: Can access "customer" from parent
And: Can access "temp" locally
When: Outside subprocess
Then: Cannot access "temp"
And: Can still access "customer"
```

**Existing Test**: `test-cases/subprocess.bpmn`

---

### 19. Data-Based Routing
**Description**: Route process based on data conditions.

**BPMN Elements**: Conditional Sequence Flows

**Test Case**:
```
Test: data_based_routing_pattern
Given: Exclusive Gateway with conditions on sequence flows
When: orderTotal > 1000
Then: Take "high-value" path
When: orderTotal <= 1000
Then: Take "standard" path
```

**Existing Test**: `test-cases/exclusive-gateway-with-condition.bpmn`

---

## Resource Patterns

### 20. Direct Assignment
**Description**: Assign task to specific user/role.

**BPMN Elements**: User Task with Assignee

**Test Case**:
```
Test: direct_assignment_pattern
Given: User task with assignee = "manager@company.com"
When: Task is activated
Then: Task handler for assignee "manager@company.com" is invoked
```

**Existing Test**: `test-cases/user-tasks-with-assignments.bpmn`

---

### 21. Role-Based Assignment
**Description**: Assign task to a role (candidate group).

**BPMN Elements**: User Task with Candidate Groups

**Test Case**:
```
Test: role_based_assignment_pattern
Given: User task with candidateGroups = "approvers"
When: Task is activated
Then: Task handler for candidate group "approvers" is invoked
And: Any user in "approvers" group can claim the task
```

**Existing Test**: `test-cases/user-tasks-with-assignments.bpmn`

---

## Event Patterns

### 22. Intermediate Message Catch Event
**Description**: Wait for an external message during process execution.

**BPMN Elements**: Intermediate Message Catch Event

**Test Case**:
```
Test: message_catch_event_pattern
Given: Process waiting at Intermediate Message Catch Event "Payment Received"
When: Message "Payment Received" is published
Then: Process continues past the event
When: Message is not published
Then: Process waits indefinitely
```

**Existing Test**: `test-cases/message-intermediate-catch-event.bpmn`

---

### 23. Intermediate Timer Event
**Description**: Wait for a specific duration.

**BPMN Elements**: Intermediate Timer Event

**Test Case**:
```
Test: timer_event_pattern
Given: Process with Timer Event duration = "PT2S" (2 seconds)
When: Timer event is reached
Then: Process waits for 2 seconds
After: 2 seconds
Then: Process continues
```

**Existing Test**: `test-cases/message-intermediate-timer-event.bpmn`

---

### 24. Link Events (GOTO Pattern)
**Description**: Jump to another location in the process.

**BPMN Elements**: Link Throw Event → Link Catch Event

**Test Case**:
```
Test: link_events_pattern
Given: Link Throw Event "goto-approval" → Link Catch Event "goto-approval"
When: Throw event is reached
Then: Process jumps to corresponding Catch event
And: Intermediate activities are skipped
```

**Existing Test**: `test-cases/simple-link-events.bpmn`

---

## Testing Strategy

### Test Organization

```
test-cases/
├── basic-patterns/
│   ├── sequence_test.bpmn
│   ├── parallel_split_test.bpmn
│   └── exclusive_choice_test.bpmn
├── advanced-patterns/
│   ├── multi_choice_test.bpmn
│   ├── discriminator_test.bpmn
│   └── deferred_choice_test.bpmn
├── data-patterns/
│   ├── task_io_mapping_test.bpmn
│   ├── variable_scoping_test.bpmn
│   └── data_routing_test.bpmn
├── resource-patterns/
│   ├── direct_assignment_test.bpmn
│   └── role_assignment_test.bpmn
└── event-patterns/
    ├── message_events_test.bpmn
    ├── timer_events_test.bpmn
    └── link_events_test.bpmn
```

### Automated Test Template

```go
func TestBPMNPattern_SequencePattern(t *testing.T) {
    // Setup
    engine := bpmn_engine.New()
    process, err := engine.LoadFromFile("test-cases/sequence_pattern.bpmn")
    assert.NoError(t, err)

    // Track execution order
    var executionOrder []string

    engine.NewTaskHandler().Id("task-a").Handler(func(job bpmn_engine.ActivatedJob) {
        executionOrder = append(executionOrder, "A")
        job.Complete(nil)
    })

    engine.NewTaskHandler().Id("task-b").Handler(func(job bpmn_engine.ActivatedJob) {
        executionOrder = append(executionOrder, "B")
        job.Complete(nil)
    })

    // Execute
    instance, err := engine.CreateAndRunInstance(process.ProcessKey, nil)
    assert.NoError(t, err)

    // Assert
    assert.Equal(t, []string{"A", "B"}, executionOrder)
    assert.Equal(t, bpmn_engine.Completed, instance.GetState())
}
```

### Fault Tolerance Testing with Redis

```go
func TestFaultTolerance_ProcessRecovery(t *testing.T) {
    // Setup Redis
    redisClient := redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
    })
    defer redisClient.Close()

    // Create service with persistence
    config := service.ServiceConfig{
        ServiceName: "test-service",
        RedisAddr: "localhost:6379",
        EnableAutoRecovery: true,
    }

    svc, err := service.NewResilientBPMNService(config)
    assert.NoError(t, err)

    err = svc.Start()
    assert.NoError(t, err)

    // Create process instance
    engine := svc.GetEngine()
    process, _ := engine.LoadFromFile("test-cases/simple_task.bpmn")
    instance, err := engine.CreateAndRunInstance(process.ProcessKey, map[string]interface{}{
        "testData": "important",
    })
    assert.NoError(t, err)
    instanceKey := instance.InstanceKey

    // Simulate crash - stop service
    svc.Stop()

    // Restart service
    svc2, err := service.NewResilientBPMNService(config)
    assert.NoError(t, err)
    err = svc2.Start()
    assert.NoError(t, err)
    defer svc2.Stop()

    // Verify recovery
    engine2 := svc2.GetEngine()
    recoveredInstance := engine2.FindProcessInstance(instanceKey)
    assert.NotNil(t, recoveredInstance)
    assert.Equal(t, instanceKey, recoveredInstance.InstanceKey)

    // Verify data integrity
    vars := recoveredInstance.GetVariables()
    assert.Equal(t, "important", vars["testData"])
}
```

---

## Pattern Coverage Matrix

| Pattern | WCP # | BPMN Element | Implementation | Test File |
|---------|-------|--------------|----------------|-----------|
| Sequence | 1 | Sequence Flow | ✅ Complete | simple_task.bpmn |
| Parallel Split | 2 | Parallel Gateway (fork) | ✅ Complete | parallel-gateway-flow.bpmn |
| Synchronization | 3 | Parallel Gateway (join) | ✅ Complete | fork-controlled-parallel-join.bpmn |
| Exclusive Choice | 4 | Exclusive Gateway (split) | ✅ Complete | exclusive-gateway-with-condition.bpmn |
| Simple Merge | 5 | Exclusive Gateway (join) | ✅ Complete | fork-controlled-exclusive-join.bpmn |
| Multi-Choice | 6 | Inclusive Gateway (split) | ✅ Complete | inclusive-gateway-with-condition.bpmn |
| Sync Merge | 7 | Inclusive Gateway (join) | ✅ Complete | inclusive-gateway-multiple-tasks.bpmn |
| Multi-Merge | 8 | Multiple flows | ✅ Complete | fork-uncontrolled-join.bpmn |
| Discriminator | 9 | Event-Based Gateway | ✅ Complete | message-EventBasedGateway.bpmn |
| Arbitrary Cycles | 10 | Loop back flow | ✅ Complete | simple-count-loop.bpmn |
| Implicit Termination | 11 | End Event | ✅ Complete | All tests |
| Multi-Instance | 12-15 | Multi-Instance | ⚠️ Not Implemented | - |
| Deferred Choice | 16 | Event-Based Gateway | ✅ Complete | message-EventBasedGateway.bpmn |
| Cancel Activity | 19 | Boundary Event | ⚠️ Not Implemented | - |
| Cancel Case | 20 | Terminate Event | ⚠️ Not Implemented | - |
| Task I/O Mapping | - | Data Mapping | ✅ Complete | service-task-input-output.bpmn |
| Variable Scoping | - | Subprocess | ✅ Complete | subprocess.bpmn |
| Direct Assignment | - | User Task Assignee | ✅ Complete | user-tasks-with-assignments.bpmn |
| Role Assignment | - | Candidate Groups | ✅ Complete | user-tasks-with-assignments.bpmn |
| Message Events | - | Intermediate Catch | ✅ Complete | message-intermediate-catch-event.bpmn |
| Timer Events | - | Timer Event | ✅ Complete | message-intermediate-timer-event.bpmn |
| Link Events | - | Link Events | ✅ Complete | simple-link-events.bpmn |

**Legend:**
- ✅ Complete: Fully implemented and tested
- ⚠️ Not Implemented: Pattern not yet supported
- 🔨 In Progress: Under development

---

## Redis-Based Fault Tolerance Patterns

### Pattern 1: Periodic Checkpoint
**Description**: Automatically persist state at regular intervals.

```go
config := redis.RedisPersistenceConfig{
    StatePersistenceInterval: 10 * time.Second, // Checkpoint every 10 seconds
}
```

### Pattern 2: Event-Driven Persistence
**Description**: Persist state after significant events.

```go
// After completing a critical task
job.Complete(outputVars)
persistenceManager.TriggerPersist()
```

### Pattern 3: Heartbeat Monitoring
**Description**: Detect failed instances via missing heartbeats.

```go
orphanedEngines, err := redis.RecoverOrphanedInstances(ctx, redisClient)
for _, engineName := range orphanedEngines {
    // Recover or reassign orphaned instances
    fmt.Printf("Found orphaned engine: %s\n", engineName)
}
```

---

## Recommendations

1. **Start with Basic Patterns**: Test sequence, parallel, exclusive patterns first
2. **Add Complexity Gradually**: Build up to multi-choice, discriminator patterns
3. **Focus on Fault Tolerance**: Ensure all tests verify state persistence and recovery
4. **Use Redis for Consistency**: All long-running workflows should use Redis persistence
5. **Monitor Heartbeats**: Implement monitoring for detecting failed engine instances
6. **Test Edge Cases**:
   - Process crashes mid-execution
   - Redis connection failures
   - Concurrent instance modifications
7. **Document Custom Patterns**: Add any domain-specific patterns to this guide

---

## Future Enhancements

- [ ] Multi-instance activity support
- [ ] Boundary event (error, timer, message) support
- [ ] Compensation handling
- [ ] Transaction boundaries
- [ ] Sub-process instance isolation
- [ ] Process instance migration between engines
- [ ] Distributed transaction coordination
- [ ] Process versioning and migration

---

**Last Updated**: 2025-11-20
**Version**: 1.0
**Maintainer**: BPMN Engine Team
