// Package ood defines the minimal OOD job-status shape the wrapper emits.
package ood

// JobStatus is the OOD-normalized status payload an adapter returns.
type JobStatus struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	ExitCode int    `json:"exit_code,omitempty"`
	Message  string `json:"message,omitempty"`
}

// OOD status constants.
const (
	StatusQueued    = "queued"
	StatusRunning   = "running"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"
	StatusUnknown   = "undetermined"
)
