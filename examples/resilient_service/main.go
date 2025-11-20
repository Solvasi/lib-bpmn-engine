package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Solvasi/lib-bpmn-engine/pkg/bpmn_engine"
	"github.com/Solvasi/lib-bpmn-engine/pkg/bpmn_engine/service"
)

func main() {
	// Configure the resilient service
	config := service.ServiceConfig{
		ServiceName:         "example-bpmn-service",
		RedisAddr:           "localhost:6379",
		RedisPassword:       "", // Set if Redis requires authentication
		RedisDB:             0,
		EnableAutoRecovery:  true,
		GracefulShutdownTimeout: 30 * time.Second,
		TaskHandlerRegistry: registerTaskHandlers,
		ProcessDefinitions:  []string{
			"../../test-cases/simple_task.bpmn",
		},
	}

	// Create the resilient service
	svc, err := service.NewResilientBPMNService(config)
	if err != nil {
		log.Fatalf("Failed to create service: %v", err)
	}

	// Start the service
	if err := svc.Start(); err != nil {
		log.Fatalf("Failed to start service: %v", err)
	}

	fmt.Println("Service is running. Press Ctrl+C to stop.")

	// Example: Create and run a process instance
	engine := svc.GetEngine()
	processInfo := engine.FindProcessesById("simple_task")
	if len(processInfo) > 0 {
		instance, err := engine.CreateAndRunInstance(processInfo[0].ProcessKey, map[string]interface{}{
			"orderAmount": 100,
			"customerId":  "CUST-123",
		})
		if err != nil {
			log.Printf("Failed to create instance: %v", err)
		} else {
			log.Printf("Created instance: %d", instance.InstanceKey)
		}
	}

	// Wait for shutdown signal
	if err := svc.Wait(); err != nil {
		log.Fatalf("Service error: %v", err)
	}
}

// registerTaskHandlers registers all task handlers for the BPMN processes
func registerTaskHandlers(engine *bpmn_engine.BpmnEngineState) error {
	// Example: Register a service task handler
	engine.NewTaskHandler().
		Id("example-task-id").
		Handler(func(job bpmn_engine.ActivatedJob) {
			fmt.Printf("Executing task: %s\n", job.ElementId())

			// Get input variables
			variables := job.GetVariables()
			fmt.Printf("Variables: %v\n", variables)

			// Perform business logic here
			time.Sleep(2 * time.Second)

			// Set output variables
			outputVars := map[string]interface{}{
				"result": "success",
				"processedAt": time.Now().Format(time.RFC3339),
			}

			// Complete the job
			job.Complete(outputVars)
			fmt.Printf("Task completed: %s\n", job.ElementId())
		})

	// Register a user task handler
	engine.NewTaskHandler().
		Type("UserTask").
		Handler(func(job bpmn_engine.ActivatedJob) {
			fmt.Printf("User task created: %s (assign to user)\n", job.ElementId())

			// In a real application, this would:
			// 1. Store the job in a database
			// 2. Notify the assigned user
			// 3. Wait for user to complete the task
			// 4. Call job.Complete() when done

			// For this example, we'll auto-complete after a delay
			go func() {
				time.Sleep(5 * time.Second)
				job.Complete(nil)
				fmt.Printf("User task completed: %s\n", job.ElementId())
			}()
		})

	return nil
}
