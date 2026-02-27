package models

import (
	"context"
	"time"
)

// TaskState is a snapshot of a task's progress
type TaskState struct {
	ID         string
	Iterations int
	Metadata   string
	Timestamp  time.Time
}
type Task interface {
	Run(ctx context.Context)
	GetState() TaskState
}
