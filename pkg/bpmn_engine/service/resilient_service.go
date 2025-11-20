package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/Solvasi/lib-bpmn-engine/pkg/bpmn_engine"
	"github.com/Solvasi/lib-bpmn-engine/pkg/bpmn_engine/redis"
	goredis "github.com/redis/go-redis/v9"
)

// ServiceConfig holds configuration for the resilient BPMN service
type ServiceConfig struct {
	// ServiceName is the unique identifier for this service instance
	ServiceName string
	// RedisAddr is the Redis server address
	RedisAddr string
	// RedisPassword is the Redis password (optional)
	RedisPassword string
	// RedisDB is the Redis database number
	RedisDB int
	// EnableAutoRecovery enables automatic recovery on startup
	EnableAutoRecovery bool
	// GracefulShutdownTimeout is the max time to wait for graceful shutdown
	GracefulShutdownTimeout time.Duration
	// TaskHandlerRegistry is a function that registers all task handlers
	TaskHandlerRegistry func(engine *bpmn_engine.BpmnEngineState) error
	// ProcessDefinitions is a list of BPMN files to load on startup
	ProcessDefinitions []string
}

// ResilientBPMNService is a fault-tolerant, long-running BPMN engine service
type ResilientBPMNService struct {
	config            ServiceConfig
	engine            *bpmn_engine.BpmnEngineState
	redisClient       *goredis.Client
	persistenceManager *redis.RedisPersistenceManager
	ctx               context.Context
	cancelFunc        context.CancelFunc
	wg                sync.WaitGroup
	shutdownCh        chan struct{}
	errorCh           chan error
}

// NewResilientBPMNService creates a new fault-tolerant BPMN service
func NewResilientBPMNService(config ServiceConfig) (*ResilientBPMNService, error) {
	if config.ServiceName == "" {
		return nil, fmt.Errorf("ServiceName is required")
	}
	if config.RedisAddr == "" {
		config.RedisAddr = "localhost:6379"
	}
	if config.GracefulShutdownTimeout == 0 {
		config.GracefulShutdownTimeout = 30 * time.Second
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Create Redis client
	redisClient := goredis.NewClient(&goredis.Options{
		Addr:     config.RedisAddr,
		Password: config.RedisPassword,
		DB:       config.RedisDB,
	})

	// Test Redis connection
	if err := redisClient.Ping(ctx).Err(); err != nil {
		cancel()
		return nil, fmt.Errorf("failed to connect to Redis at %s: %w", config.RedisAddr, err)
	}

	service := &ResilientBPMNService{
		config:      config,
		redisClient: redisClient,
		ctx:         ctx,
		cancelFunc:  cancel,
		shutdownCh:  make(chan struct{}),
		errorCh:     make(chan error, 10),
	}

	return service, nil
}

// Start initializes and starts the resilient BPMN service
func (s *ResilientBPMNService) Start() error {
	fmt.Printf("Starting Resilient BPMN Service: %s\n", s.config.ServiceName)

	// Create or restore engine
	if err := s.initializeEngine(); err != nil {
		return fmt.Errorf("failed to initialize engine: %w", err)
	}

	// Setup persistence manager
	persistConfig := redis.RedisPersistenceConfig{
		RedisClient:       s.redisClient,
		EngineName:        s.config.ServiceName,
		EnableAutoRecovery: s.config.EnableAutoRecovery,
	}

	persistManager, err := redis.NewRedisPersistenceManager(s.engine, persistConfig)
	if err != nil {
		return fmt.Errorf("failed to create persistence manager: %w", err)
	}
	s.persistenceManager = persistManager

	// Start persistence manager
	if err := s.persistenceManager.Start(); err != nil {
		return fmt.Errorf("failed to start persistence manager: %w", err)
	}

	// Register task handlers
	if s.config.TaskHandlerRegistry != nil {
		if err := s.config.TaskHandlerRegistry(s.engine); err != nil {
			return fmt.Errorf("failed to register task handlers: %w", err)
		}
	}

	// Load process definitions (if not restored from state)
	if len(s.engine.ProcessInstances()) == 0 && len(s.config.ProcessDefinitions) > 0 {
		if err := s.loadProcessDefinitions(); err != nil {
			return fmt.Errorf("failed to load process definitions: %w", err)
		}
	}

	// Start signal handler
	s.wg.Add(1)
	go s.handleSignals()

	// Start health check loop
	s.wg.Add(1)
	go s.healthCheckLoop()

	fmt.Printf("Resilient BPMN Service started successfully\n")
	return nil
}

// Stop gracefully stops the service
func (s *ResilientBPMNService) Stop() error {
	fmt.Printf("Stopping Resilient BPMN Service: %s\n", s.config.ServiceName)

	// Signal shutdown
	close(s.shutdownCh)

	// Cancel context
	s.cancelFunc()

	// Wait for goroutines with timeout
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("All goroutines stopped")
	case <-time.After(s.config.GracefulShutdownTimeout):
		fmt.Println("Warning: Graceful shutdown timeout exceeded")
	}

	// Stop persistence manager (final state save)
	if s.persistenceManager != nil {
		if err := s.persistenceManager.Stop(); err != nil {
			return fmt.Errorf("error stopping persistence manager: %w", err)
		}
	}

	// Close Redis client
	if err := s.redisClient.Close(); err != nil {
		return fmt.Errorf("error closing Redis client: %w", err)
	}

	fmt.Printf("Resilient BPMN Service stopped\n")
	return nil
}

// Wait blocks until the service shuts down
func (s *ResilientBPMNService) Wait() error {
	<-s.shutdownCh
	return nil
}

// GetEngine returns the underlying BPMN engine
func (s *ResilientBPMNService) GetEngine() *bpmn_engine.BpmnEngineState {
	return s.engine
}

// TriggerPersist requests an immediate state persistence
func (s *ResilientBPMNService) TriggerPersist() {
	if s.persistenceManager != nil {
		s.persistenceManager.TriggerPersist()
	}
}

// initializeEngine creates or restores the BPMN engine
func (s *ResilientBPMNService) initializeEngine() error {
	// Try to restore from Redis first
	if s.config.EnableAutoRecovery {
		engine, err := s.tryRestoreEngine()
		if err == nil && engine != nil {
			fmt.Printf("Successfully restored engine state from Redis\n")
			s.engine = engine
			return nil
		}
		fmt.Printf("No existing state found, creating new engine\n")
	}

	// Create new engine
	engine := bpmn_engine.NewWithName(s.config.ServiceName)
	s.engine = &engine
	return nil
}

// tryRestoreEngine attempts to restore engine state from Redis
func (s *ResilientBPMNService) tryRestoreEngine() (*bpmn_engine.BpmnEngineState, error) {
	stateKey := redis.RedisKeyEngineState + s.config.ServiceName

	// Check if state exists
	exists, err := s.redisClient.Exists(s.ctx, stateKey).Result()
	if err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, fmt.Errorf("no state found in Redis")
	}

	// Retrieve state snapshot
	snapshotBytes, err := s.redisClient.Get(s.ctx, stateKey).Bytes()
	if err != nil {
		return nil, fmt.Errorf("failed to get state from Redis: %w", err)
	}

	// Unmarshal snapshot
	var snapshot redis.StateSnapshot
	if err := json.Unmarshal(snapshotBytes, &snapshot); err != nil {
		return nil, fmt.Errorf("failed to unmarshal snapshot: %w", err)
	}

	// Restore engine
	engine, err := bpmn_engine.Unmarshal(snapshot.StateData)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal engine state: %w", err)
	}

	return &engine, nil
}

// loadProcessDefinitions loads BPMN process definitions
func (s *ResilientBPMNService) loadProcessDefinitions() error {
	for _, bpmnFile := range s.config.ProcessDefinitions {
		fmt.Printf("Loading BPMN definition: %s\n", bpmnFile)
		processInfo, err := s.engine.LoadFromFile(bpmnFile)
		if err != nil {
			return fmt.Errorf("failed to load %s: %w", bpmnFile, err)
		}
		fmt.Printf("Loaded process: %s (key: %d, version: %d)\n",
			processInfo.BpmnProcessId, processInfo.ProcessKey, processInfo.Version)
	}
	return nil
}

// handleSignals handles OS signals for graceful shutdown
func (s *ResilientBPMNService) handleSignals() {
	defer s.wg.Done()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		fmt.Printf("\nReceived signal: %v\n", sig)
		if err := s.Stop(); err != nil {
			s.errorCh <- err
		}
	case <-s.ctx.Done():
		return
	}
}

// healthCheckLoop performs periodic health checks
func (s *ResilientBPMNService) healthCheckLoop() {
	defer s.wg.Done()

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.performHealthCheck()
		}
	}
}

// performHealthCheck checks service health
func (s *ResilientBPMNService) performHealthCheck() {
	// Check Redis connectivity
	if err := s.redisClient.Ping(s.ctx).Err(); err != nil {
		fmt.Printf("Health check FAILED: Redis ping failed: %v\n", err)
		return
	}

	// Report metrics
	instances := s.engine.ProcessInstances()
	activeCount := 0
	completedCount := 0
	for _, instance := range instances {
		switch instance.GetState() {
		case bpmn_engine.Active:
			activeCount++
		case bpmn_engine.Completed:
			completedCount++
		}
	}

	fmt.Printf("Health check OK - Active instances: %d, Completed: %d, Total: %d\n",
		activeCount, completedCount, len(instances))
}
