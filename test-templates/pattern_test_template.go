package test_templates

import (
	"testing"
	"time"

	"github.com/Solvasi/lib-bpmn-engine/pkg/bpmn_engine"
	"github.com/stretchr/testify/assert"
)

// TestTemplate_SequencePattern demonstrates testing a basic sequence pattern
func TestTemplate_SequencePattern(t *testing.T) {
	// Setup
	engine := bpmn_engine.New()
	process, err := engine.LoadFromFile("../test-cases/simple_task.bpmn")
	assert.NoError(t, err)
	assert.NotNil(t, process)

	// Track execution order
	var executionOrder []string

	// Register task handlers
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
	assert.NotNil(t, instance)

	// Assert sequence
	assert.Equal(t, []string{"A", "B"}, executionOrder, "Tasks should execute in order")
	assert.Equal(t, bpmn_engine.Completed, instance.GetState())
}

// TestTemplate_ParallelSplit demonstrates testing parallel execution
func TestTemplate_ParallelSplit(t *testing.T) {
	// Setup
	engine := bpmn_engine.New()
	process, err := engine.LoadFromFile("../test-cases/parallel-gateway-flow.bpmn")
	assert.NoError(t, err)

	// Track parallel execution
	taskACompleted := false
	taskBCompleted := false

	engine.NewTaskHandler().Id("parallel-task-a").Handler(func(job bpmn_engine.ActivatedJob) {
		taskACompleted = true
		job.Complete(nil)
	})

	engine.NewTaskHandler().Id("parallel-task-b").Handler(func(job bpmn_engine.ActivatedJob) {
		taskBCompleted = true
		job.Complete(nil)
	})

	// Execute
	instance, err := engine.CreateAndRunInstance(process.ProcessKey, nil)
	assert.NoError(t, err)

	// Assert both tasks executed
	assert.True(t, taskACompleted, "Task A should complete")
	assert.True(t, taskBCompleted, "Task B should complete")
	assert.Equal(t, bpmn_engine.Completed, instance.GetState())
}

// TestTemplate_ExclusiveGateway demonstrates testing conditional routing
func TestTemplate_ExclusiveGateway(t *testing.T) {
	// Setup
	engine := bpmn_engine.New()
	process, err := engine.LoadFromFile("../test-cases/exclusive-gateway-with-condition.bpmn")
	assert.NoError(t, err)

	// Test case 1: High value path
	t.Run("HighValuePath", func(t *testing.T) {
		highValuePath := false
		lowValuePath := false

		engine.NewTaskHandler().Id("high-value-task").Handler(func(job bpmn_engine.ActivatedJob) {
			highValuePath = true
			job.Complete(nil)
		})

		engine.NewTaskHandler().Id("low-value-task").Handler(func(job bpmn_engine.ActivatedJob) {
			lowValuePath = true
			job.Complete(nil)
		})

		instance, err := engine.CreateAndRunInstance(process.ProcessKey, map[string]interface{}{
			"amount": 1500,
		})
		assert.NoError(t, err)
		assert.True(t, highValuePath, "High value path should be taken")
		assert.False(t, lowValuePath, "Low value path should NOT be taken")
		assert.Equal(t, bpmn_engine.Completed, instance.GetState())
	})

	// Test case 2: Low value path
	t.Run("LowValuePath", func(t *testing.T) {
		highValuePath := false
		lowValuePath := false

		engine.NewTaskHandler().Id("high-value-task").Handler(func(job bpmn_engine.ActivatedJob) {
			highValuePath = true
			job.Complete(nil)
		})

		engine.NewTaskHandler().Id("low-value-task").Handler(func(job bpmn_engine.ActivatedJob) {
			lowValuePath = true
			job.Complete(nil)
		})

		instance, err := engine.CreateAndRunInstance(process.ProcessKey, map[string]interface{}{
			"amount": 500,
		})
		assert.NoError(t, err)
		assert.False(t, highValuePath, "High value path should NOT be taken")
		assert.True(t, lowValuePath, "Low value path should be taken")
		assert.Equal(t, bpmn_engine.Completed, instance.GetState())
	})
}

// TestTemplate_InclusiveGateway demonstrates testing multi-choice pattern
func TestTemplate_InclusiveGateway(t *testing.T) {
	// Setup
	engine := bpmn_engine.New()
	process, err := engine.LoadFromFile("../test-cases/inclusive-gateway-with-condition.bpmn")
	assert.NoError(t, err)

	t.Run("MultiplePathsActive", func(t *testing.T) {
		pathA := false
		pathB := false
		pathC := false

		engine.NewTaskHandler().Id("task-a").Handler(func(job bpmn_engine.ActivatedJob) {
			pathA = true
			job.Complete(nil)
		})

		engine.NewTaskHandler().Id("task-b").Handler(func(job bpmn_engine.ActivatedJob) {
			pathB = true
			job.Complete(nil)
		})

		engine.NewTaskHandler().Id("task-c").Handler(func(job bpmn_engine.ActivatedJob) {
			pathC = true
			job.Complete(nil)
		})

		instance, err := engine.CreateAndRunInstance(process.ProcessKey, map[string]interface{}{
			"urgent":       true,
			"international": true,
			"giftWrap":     false,
		})
		assert.NoError(t, err)
		assert.True(t, pathA, "Path A should be taken")
		assert.True(t, pathB, "Path B should be taken")
		assert.False(t, pathC, "Path C should NOT be taken")
		assert.Equal(t, bpmn_engine.Completed, instance.GetState())
	})
}

// TestTemplate_MessageEvent demonstrates testing message-based patterns
func TestTemplate_MessageEvent(t *testing.T) {
	// Setup
	engine := bpmn_engine.New()
	process, err := engine.LoadFromFile("../test-cases/message-intermediate-catch-event.bpmn")
	assert.NoError(t, err)

	beforeMessage := false
	afterMessage := false

	engine.NewTaskHandler().Id("before-message").Handler(func(job bpmn_engine.ActivatedJob) {
		beforeMessage = true
		job.Complete(nil)
	})

	engine.NewTaskHandler().Id("after-message").Handler(func(job bpmn_engine.ActivatedJob) {
		afterMessage = true
		job.Complete(nil)
	})

	// Start instance (will wait at message event)
	instance, err := engine.CreateAndRunInstance(process.ProcessKey, nil)
	assert.NoError(t, err)

	// Assert: before message task completed, after message task waiting
	assert.True(t, beforeMessage, "Before message task should complete")
	assert.False(t, afterMessage, "After message task should wait")
	assert.Equal(t, bpmn_engine.Active, instance.GetState())

	// Publish message to resume process
	err = engine.PublishEventForInstance("payment-received", instance.InstanceKey, nil)
	assert.NoError(t, err)

	// Continue instance
	_, err = engine.RunOrContinueInstance(instance.InstanceKey)
	assert.NoError(t, err)

	// Assert: process completed
	assert.True(t, afterMessage, "After message task should complete")
	assert.Equal(t, bpmn_engine.Completed, instance.GetState())
}

// TestTemplate_TimerEvent demonstrates testing timer-based patterns
func TestTemplate_TimerEvent(t *testing.T) {
	// Setup
	engine := bpmn_engine.New()
	process, err := engine.LoadFromFile("../test-cases/message-intermediate-timer-event.bpmn")
	assert.NoError(t, err)

	beforeTimer := false
	afterTimer := false

	engine.NewTaskHandler().Id("before-timer").Handler(func(job bpmn_engine.ActivatedJob) {
		beforeTimer = true
		job.Complete(nil)
	})

	engine.NewTaskHandler().Id("after-timer").Handler(func(job bpmn_engine.ActivatedJob) {
		afterTimer = true
		job.Complete(nil)
	})

	// Start instance
	instance, err := engine.CreateAndRunInstance(process.ProcessKey, nil)
	assert.NoError(t, err)

	// Assert: before timer task completed
	assert.True(t, beforeTimer, "Before timer task should complete")
	assert.False(t, afterTimer, "After timer task should wait")
	assert.Equal(t, bpmn_engine.Active, instance.GetState())

	// Wait for timer (assuming PT2S = 2 seconds)
	time.Sleep(2100 * time.Millisecond)

	// Continue instance after timer
	_, err = engine.RunOrContinueInstance(instance.InstanceKey)
	assert.NoError(t, err)

	// Assert: process completed
	assert.True(t, afterTimer, "After timer task should complete")
	assert.Equal(t, bpmn_engine.Completed, instance.GetState())
}

// TestTemplate_DataMapping demonstrates testing input/output variable mapping
func TestTemplate_DataMapping(t *testing.T) {
	// Setup
	engine := bpmn_engine.New()
	process, err := engine.LoadFromFile("../test-cases/service-task-input-output.bpmn")
	assert.NoError(t, err)

	engine.NewTaskHandler().Id("data-task").Handler(func(job bpmn_engine.ActivatedJob) {
		// Get input variables
		vars := job.GetVariables()
		inputValue := vars["inputVar"].(float64)

		// Process and set output
		outputVars := map[string]interface{}{
			"outputVar": inputValue * 2,
		}
		job.Complete(outputVars)
	})

	// Execute with input data
	instance, err := engine.CreateAndRunInstance(process.ProcessKey, map[string]interface{}{
		"inputVar": 10.0,
	})
	assert.NoError(t, err)

	// Assert output data
	vars := instance.GetVariables()
	assert.Equal(t, 20.0, vars["outputVar"], "Output should be input * 2")
	assert.Equal(t, bpmn_engine.Completed, instance.GetState())
}

// TestTemplate_UserTaskAssignment demonstrates testing task assignment patterns
func TestTemplate_UserTaskAssignment(t *testing.T) {
	// Setup
	engine := bpmn_engine.New()
	process, err := engine.LoadFromFile("../test-cases/user-tasks-with-assignments.bpmn")
	assert.NoError(t, err)

	// Test assignee-based assignment
	t.Run("DirectAssignment", func(t *testing.T) {
		assigneeReceived := false

		engine.NewTaskHandler().Assignee("john.doe@example.com").Handler(func(job bpmn_engine.ActivatedJob) {
			assigneeReceived = true
			assert.Equal(t, "john.doe@example.com", job.GetHeader("assignee"))
			job.Complete(nil)
		})

		instance, err := engine.CreateAndRunInstance(process.ProcessKey, nil)
		assert.NoError(t, err)
		assert.True(t, assigneeReceived, "Task should be assigned to specific user")
		assert.Equal(t, bpmn_engine.Completed, instance.GetState())
	})

	// Test candidate group assignment
	t.Run("RoleBasedAssignment", func(t *testing.T) {
		groupReceived := false

		engine.NewTaskHandler().CandidateGroup("managers").Handler(func(job bpmn_engine.ActivatedJob) {
			groupReceived = true
			job.Complete(nil)
		})

		instance, err := engine.CreateAndRunInstance(process.ProcessKey, nil)
		assert.NoError(t, err)
		assert.True(t, groupReceived, "Task should be assigned to candidate group")
		assert.Equal(t, bpmn_engine.Completed, instance.GetState())
	})
}

// TestTemplate_Subprocess demonstrates testing subprocess patterns
func TestTemplate_Subprocess(t *testing.T) {
	// Setup
	engine := bpmn_engine.New()
	process, err := engine.LoadFromFile("../test-cases/subprocess.bpmn")
	assert.NoError(t, err)

	mainProcessTask := false
	subprocessTask := false

	engine.NewTaskHandler().Id("main-task").Handler(func(job bpmn_engine.ActivatedJob) {
		mainProcessTask = true
		job.Complete(nil)
	})

	engine.NewTaskHandler().Id("subprocess-task").Handler(func(job bpmn_engine.ActivatedJob) {
		subprocessTask = true
		// Access parent variables
		vars := job.GetVariables()
		parentVar := vars["parentVariable"]
		assert.NotNil(t, parentVar, "Should access parent variables")
		job.Complete(nil)
	})

	// Execute
	instance, err := engine.CreateAndRunInstance(process.ProcessKey, map[string]interface{}{
		"parentVariable": "from-parent",
	})
	assert.NoError(t, err)
	assert.True(t, mainProcessTask, "Main process task should execute")
	assert.True(t, subprocessTask, "Subprocess task should execute")
	assert.Equal(t, bpmn_engine.Completed, instance.GetState())
}

// TestTemplate_Loop demonstrates testing loop patterns
func TestTemplate_Loop(t *testing.T) {
	// Setup
	engine := bpmn_engine.New()
	process, err := engine.LoadFromFile("../test-cases/simple-count-loop.bpmn")
	assert.NoError(t, err)

	loopIterations := 0

	engine.NewTaskHandler().Id("loop-task").Handler(func(job bpmn_engine.ActivatedJob) {
		loopIterations++
		vars := job.GetVariables()
		counter := int(vars["counter"].(float64))

		// Increment counter
		job.Complete(map[string]interface{}{
			"counter": counter + 1,
		})
	})

	// Execute with initial counter
	instance, err := engine.CreateAndRunInstance(process.ProcessKey, map[string]interface{}{
		"counter": 0,
		"maxIterations": 3,
	})
	assert.NoError(t, err)
	assert.Equal(t, 3, loopIterations, "Should loop 3 times")
	assert.Equal(t, bpmn_engine.Completed, instance.GetState())
}
