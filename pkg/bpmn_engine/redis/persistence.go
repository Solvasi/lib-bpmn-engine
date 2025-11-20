package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Solvasi/lib-bpmn-engine/pkg/bpmn_engine"
	"github.com/redis/go-redis/v9"
)

const (
	// RedisKeyPrefix is the prefix for all Redis keys used by the engine
	RedisKeyPrefix = "bpmn:engine:"
	// RedisKeyEngineState stores the full engine state
	RedisKeyEngineState = RedisKeyPrefix + "state:"
	// RedisKeyProcessInstance stores individual process instance states
	RedisKeyProcessInstance = RedisKeyPrefix + "instance:"
	// RedisKeyHeartbeat stores heartbeat information for fault detection
	RedisKeyHeartbeat = RedisKeyPrefix + "heartbeat:"
	// RedisKeyLock is used for distributed locking
	RedisKeyLock = RedisKeyPrefix + "lock:"
	// DefaultHeartbeatInterval is the default interval for heartbeat updates
	DefaultHeartbeatInterval = 5 * time.Second
	// DefaultLockTimeout is the default timeout for distributed locks
	DefaultLockTimeout = 30 * time.Second
	// DefaultStatePersistenceInterval is how often to persist state automatically
	DefaultStatePersistenceInterval = 10 * time.Second
)

// RedisPersistenceConfig holds configuration for Redis-based persistence
type RedisPersistenceConfig struct {
	// RedisClient is the Redis client instance
	RedisClient *redis.Client
	// EngineName is the unique identifier for this engine instance
	EngineName string
	// HeartbeatInterval is how often to send heartbeats
	HeartbeatInterval time.Duration
	// LockTimeout is how long locks are held
	LockTimeout time.Duration
	// StatePersistenceInterval is how often to auto-persist state
	StatePersistenceInterval time.Duration
	// EnableAutoRecovery enables automatic recovery of orphaned instances
	EnableAutoRecovery bool
}

// RedisPersistenceManager handles Redis-based persistence for fault tolerance
type RedisPersistenceManager struct {
	config      RedisPersistenceConfig
	ctx         context.Context
	cancelFunc  context.CancelFunc
	engine      *bpmn_engine.BpmnEngineState
	stateKey    string
	heartbeatCh chan struct{}
	persistCh   chan struct{}
}

// NewRedisPersistenceManager creates a new Redis-based persistence manager
func NewRedisPersistenceManager(engine *bpmn_engine.BpmnEngineState, config RedisPersistenceConfig) (*RedisPersistenceManager, error) {
	if config.RedisClient == nil {
		return nil, fmt.Errorf("RedisClient is required")
	}
	if config.EngineName == "" {
		return nil, fmt.Errorf("EngineName is required")
	}
	if config.HeartbeatInterval == 0 {
		config.HeartbeatInterval = DefaultHeartbeatInterval
	}
	if config.LockTimeout == 0 {
		config.LockTimeout = DefaultLockTimeout
	}
	if config.StatePersistenceInterval == 0 {
		config.StatePersistenceInterval = DefaultStatePersistenceInterval
	}

	ctx, cancel := context.WithCancel(context.Background())

	manager := &RedisPersistenceManager{
		config:      config,
		ctx:         ctx,
		cancelFunc:  cancel,
		engine:      engine,
		stateKey:    RedisKeyEngineState + config.EngineName,
		heartbeatCh: make(chan struct{}, 1),
		persistCh:   make(chan struct{}, 1),
	}

	return manager, nil
}

// Start begins the persistence manager's background tasks
func (pm *RedisPersistenceManager) Start() error {
	// Try to recover state first
	if err := pm.RestoreState(); err != nil {
		// Log but don't fail - might be first run
		fmt.Printf("Note: Could not restore state (might be first run): %v\n", err)
	}

	// Start heartbeat goroutine
	go pm.heartbeatLoop()

	// Start auto-persistence goroutine
	go pm.autoPersistLoop()

	// Register initial heartbeat
	if err := pm.updateHeartbeat(); err != nil {
		return fmt.Errorf("failed to register initial heartbeat: %w", err)
	}

	return nil
}

// Stop gracefully shuts down the persistence manager
func (pm *RedisPersistenceManager) Stop() error {
	pm.cancelFunc()

	// Final state persistence
	if err := pm.PersistState(); err != nil {
		return fmt.Errorf("failed to persist final state: %w", err)
	}

	// Remove heartbeat
	return pm.config.RedisClient.Del(pm.ctx, pm.heartbeatKey()).Err()
}

// PersistState saves the current engine state to Redis
func (pm *RedisPersistenceManager) PersistState() error {
	// Acquire lock to prevent concurrent modifications
	lock, err := pm.acquireLock("persist")
	if err != nil {
		return fmt.Errorf("failed to acquire lock for persistence: %w", err)
	}
	defer pm.releaseLock(lock)

	// Marshal engine state
	stateBytes := pm.engine.Marshal()

	// Create state snapshot with metadata
	snapshot := StateSnapshot{
		Version:    1,
		Timestamp:  time.Now(),
		EngineName: pm.config.EngineName,
		StateData:  stateBytes,
	}

	snapshotBytes, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("failed to marshal state snapshot: %w", err)
	}

	// Store in Redis with expiration (7 days for safety)
	err = pm.config.RedisClient.Set(pm.ctx, pm.stateKey, snapshotBytes, 7*24*time.Hour).Err()
	if err != nil {
		return fmt.Errorf("failed to store state in Redis: %w", err)
	}

	return nil
}

// RestoreState restores the engine state from Redis
func (pm *RedisPersistenceManager) RestoreState() error {
	// Retrieve state from Redis
	snapshotBytes, err := pm.config.RedisClient.Get(pm.ctx, pm.stateKey).Bytes()
	if err == redis.Nil {
		return fmt.Errorf("no state found in Redis")
	}
	if err != nil {
		return fmt.Errorf("failed to retrieve state from Redis: %w", err)
	}

	// Unmarshal snapshot
	var snapshot StateSnapshot
	if err := json.Unmarshal(snapshotBytes, &snapshot); err != nil {
		return fmt.Errorf("failed to unmarshal state snapshot: %w", err)
	}

	// Restore engine state
	restoredEngine, err := bpmn_engine.Unmarshal(snapshot.StateData)
	if err != nil {
		return fmt.Errorf("failed to unmarshal engine state: %w", err)
	}

	// Replace current engine state
	*pm.engine = restoredEngine

	return nil
}

// PersistProcessInstance saves a single process instance to Redis (for granular persistence)
func (pm *RedisPersistenceManager) PersistProcessInstance(instanceKey int64) error {
	instance := pm.engine.FindProcessInstance(instanceKey)
	if instance == nil {
		return fmt.Errorf("process instance %d not found", instanceKey)
	}

	instanceBytes, err := json.Marshal(instance)
	if err != nil {
		return fmt.Errorf("failed to marshal process instance: %w", err)
	}

	key := fmt.Sprintf("%s%s:%d", RedisKeyProcessInstance, pm.config.EngineName, instanceKey)
	err = pm.config.RedisClient.Set(pm.ctx, key, instanceBytes, 24*time.Hour).Err()
	if err != nil {
		return fmt.Errorf("failed to store process instance in Redis: %w", err)
	}

	return nil
}

// heartbeatLoop sends periodic heartbeats to indicate the engine is alive
func (pm *RedisPersistenceManager) heartbeatLoop() {
	ticker := time.NewTicker(pm.config.HeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-pm.ctx.Done():
			return
		case <-ticker.C:
			if err := pm.updateHeartbeat(); err != nil {
				fmt.Printf("Error updating heartbeat: %v\n", err)
			}
		case <-pm.heartbeatCh:
			if err := pm.updateHeartbeat(); err != nil {
				fmt.Printf("Error updating heartbeat: %v\n", err)
			}
		}
	}
}

// autoPersistLoop automatically persists state at regular intervals
func (pm *RedisPersistenceManager) autoPersistLoop() {
	ticker := time.NewTicker(pm.config.StatePersistenceInterval)
	defer ticker.Stop()

	for {
		select {
		case <-pm.ctx.Done():
			return
		case <-ticker.C:
			if err := pm.PersistState(); err != nil {
				fmt.Printf("Error auto-persisting state: %v\n", err)
			}
		case <-pm.persistCh:
			if err := pm.PersistState(); err != nil {
				fmt.Printf("Error persisting state on demand: %v\n", err)
			}
		}
	}
}

// updateHeartbeat updates the heartbeat timestamp in Redis
func (pm *RedisPersistenceManager) updateHeartbeat() error {
	heartbeat := Heartbeat{
		EngineName:    pm.config.EngineName,
		LastHeartbeat: time.Now(),
		ProcessCount:  len(pm.engine.ProcessInstances()),
	}

	heartbeatBytes, err := json.Marshal(heartbeat)
	if err != nil {
		return err
	}

	key := pm.heartbeatKey()
	// Set with expiration = 3x heartbeat interval for fault detection
	expiration := pm.config.HeartbeatInterval * 3
	return pm.config.RedisClient.Set(pm.ctx, key, heartbeatBytes, expiration).Err()
}

// acquireLock acquires a distributed lock with the given name
func (pm *RedisPersistenceManager) acquireLock(lockName string) (string, error) {
	lockKey := RedisKeyLock + pm.config.EngineName + ":" + lockName
	lockValue := fmt.Sprintf("%d", time.Now().UnixNano())

	// Try to acquire lock with NX (only if not exists)
	acquired, err := pm.config.RedisClient.SetNX(pm.ctx, lockKey, lockValue, pm.config.LockTimeout).Result()
	if err != nil {
		return "", err
	}

	if !acquired {
		return "", fmt.Errorf("could not acquire lock %s", lockName)
	}

	return lockValue, nil
}

// releaseLock releases a distributed lock
func (pm *RedisPersistenceManager) releaseLock(lockValue string) error {
	// Use Lua script for atomic check-and-delete
	script := redis.NewScript(`
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`)

	lockKey := RedisKeyLock + pm.config.EngineName
	_, err := script.Run(pm.ctx, pm.config.RedisClient, []string{lockKey}, lockValue).Result()
	return err
}

// heartbeatKey returns the Redis key for this engine's heartbeat
func (pm *RedisPersistenceManager) heartbeatKey() string {
	return RedisKeyHeartbeat + pm.config.EngineName
}

// TriggerPersist requests an immediate state persistence
func (pm *RedisPersistenceManager) TriggerPersist() {
	select {
	case pm.persistCh <- struct{}{}:
	default:
		// Channel full, persistence already queued
	}
}

// StateSnapshot represents a point-in-time snapshot of engine state
type StateSnapshot struct {
	Version    int       `json:"version"`
	Timestamp  time.Time `json:"timestamp"`
	EngineName string    `json:"engine_name"`
	StateData  []byte    `json:"state_data"`
}

// Heartbeat represents engine liveness information
type Heartbeat struct {
	EngineName    string    `json:"engine_name"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	ProcessCount  int       `json:"process_count"`
}

// RecoverOrphanedInstances identifies and recovers process instances from failed engines
func RecoverOrphanedInstances(ctx context.Context, redisClient *redis.Client) ([]string, error) {
	var orphanedEngines []string

	// Scan for all heartbeat keys
	iter := redisClient.Scan(ctx, 0, RedisKeyHeartbeat+"*", 100).Iterator()
	for iter.Next(ctx) {
		key := iter.Val()

		// Check if heartbeat is stale
		heartbeatBytes, err := redisClient.Get(ctx, key).Bytes()
		if err == redis.Nil {
			// Heartbeat expired, engine is likely dead
			engineName := key[len(RedisKeyHeartbeat):]
			orphanedEngines = append(orphanedEngines, engineName)
			continue
		}
		if err != nil {
			fmt.Printf("Error reading heartbeat %s: %v\n", key, err)
			continue
		}

		var heartbeat Heartbeat
		if err := json.Unmarshal(heartbeatBytes, &heartbeat); err != nil {
			fmt.Printf("Error unmarshaling heartbeat %s: %v\n", key, err)
			continue
		}

		// Check if heartbeat is too old (should not happen if expiration works)
		if time.Since(heartbeat.LastHeartbeat) > DefaultHeartbeatInterval*3 {
			orphanedEngines = append(orphanedEngines, heartbeat.EngineName)
		}
	}

	return orphanedEngines, iter.Err()
}
