package models

import "time"

type TaskStatus string

const (
	StatusRunning   TaskStatus = "RUNNING"
	StatusCompleted TaskStatus = "COMPLETED"
	StatusMigrating TaskStatus = "MIGRATING"
)

type MigrationEnvelope struct {
	TaskID        string
	TaskType      string
	Status        TaskStatus
	ReturnAddress string
	Payload       map[string]interface{} // Must be Capital P
	Timestamp     time.Time              // Must be Capital T
}
