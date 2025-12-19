package storage

import "time"

// JobStatus representa el estado de un job
type JobStatus string

const (
	StatusPending   JobStatus = "pending"
	StatusRunning   JobStatus = "running"
	StatusCompleted JobStatus = "completed"
	StatusFailed    JobStatus = "failed"
	StatusKilled    JobStatus = "killed"
)

// Job representa un trabajo ejecutado
type Job struct {
	ID           string    `json:"id"`
	Image        string    `json:"image"`
	Command      string    `json:"command"`
	Status       JobStatus `json:"status"`
	ContainerID  string    `json:"container_id"`
	ExitCode     int       `json:"exit_code"`
	CreatedAt    time.Time `json:"created_at"`
	StartedAt    *time.Time `json:"started_at,omitempty"`
	FinishedAt   *time.Time `json:"finished_at,omitempty"`
	Retries      int       `json:"retries"`
	MaxRetries   int       `json:"max_retries"`
	CPULimit     string    `json:"cpu_limit,omitempty"`
	MemoryLimit  string    `json:"memory_limit,omitempty"`
}

// LogEntry representa una entrada de log
type LogEntry struct {
	ID        int64     `json:"id"`
	JobID     string    `json:"job_id"`
	Timestamp time.Time `json:"timestamp"`
	Stream    string    `json:"stream"` // stdout o stderr
	Message   string    `json:"message"`
}
