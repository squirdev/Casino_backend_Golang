package utils

import (
	"context"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
)

// TaskExecutor defines the interface for executable tasks
type TaskExecutor interface {
	Execute(args []string) error
}

// CronManager manages distributed cron jobs using Asynq
type CronManager struct {
	client    *asynq.Client
	scheduler *asynq.Scheduler
	server    *asynq.Server
	mux       *asynq.ServeMux
}

// NewCronManager creates a new distributed cron manager
func NewCronManager() *CronManager {
	rdb := asynq.RedisClusterClientOpt{
		Addrs:    Cfg.Redis.Addr,
		Password: Cfg.Redis.Password,
	}

	client := asynq.NewClient(rdb)

	scheduler := asynq.NewScheduler(rdb, &asynq.SchedulerOpts{
		Location: time.FixedZone("CST", 8*3600), // 东八区 (UTC+8)
	})

	server := asynq.NewServer(rdb, asynq.Config{
		Concurrency: 10,
		Queues: map[string]int{
			"default": 1,
		},
		// Disable retry for cron tasks - tasks will not be retried on failure
		RetryDelayFunc: func(n int, e error, t *asynq.Task) time.Duration {
			return 0 // Return 0 to indicate no retry
		},
	})

	mux := asynq.NewServeMux()

	return &CronManager{
		client:    client,
		scheduler: scheduler,
		server:    server,
		mux:       mux,
	}
}

// RegisterTasks registers tasks as cron jobs with their executors
func (cm *CronManager) RegisterTasks(taskTypePrefix string, tasks map[string]TaskExecutor, cronSpec string, args []string) {
	// Register scheduled tasks
	for key := range tasks {
		taskType := fmt.Sprintf("%s:%s", taskTypePrefix, key)
		_, err := cm.scheduler.Register(cronSpec, asynq.NewTask(taskType, []byte{}))
		if err != nil {
			fmt.Printf("Failed to register task %s: %v\n", taskType, err)
		}
	}

	// Register task handlers
	for key, item := range tasks {
		taskType := fmt.Sprintf("%s:%s", taskTypePrefix, key)
		cm.mux.HandleFunc(taskType, func(ctx context.Context, t *asynq.Task) error {
			fmt.Printf("CronManager.RegisterTasks=%v,%v\n", key, item.Execute(args))
			return nil
		})
	}
}

// RegisterTask registers a single task as a cron job
func (cm *CronManager) RegisterTask(taskType string, executor TaskExecutor, cronSpec string, args []string) {
	// Register scheduled task
	_, err := cm.scheduler.Register(cronSpec, asynq.NewTask(taskType, []byte{}))
	if err != nil {
		fmt.Printf("Failed to register task %s: %v\n", taskType, err)
	}

	// Register task handler
	cm.mux.HandleFunc(taskType, func(ctx context.Context, t *asynq.Task) error {
		fmt.Printf("CronManager.RegisterTask=%v,%v\n", args, executor.Execute(args))
		return nil
	})
}

// Start begins the cron scheduler and worker server
func (cm *CronManager) Start() error {
	// Start scheduler
	if err := cm.scheduler.Start(); err != nil {
		return fmt.Errorf("failed to start scheduler: %w", err)
	}

	// Start worker server
	if err := cm.server.Start(cm.mux); err != nil {
		return fmt.Errorf("failed to start server: %w", err)
	}

	return nil
}

// Stop gracefully shuts down the cron manager
func (cm *CronManager) Stop() {
	cm.scheduler.Shutdown()
	cm.server.Shutdown()
	cm.client.Close()
}

// Wait blocks until shutdown signal
func (cm *CronManager) Wait() {
	select {}
}
