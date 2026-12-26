package testgen

import (
	"fmt"
	"time"
)

// ValidationError represents a structured test-data generation input validation failure.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

// GenerateTestdataInput carries validated parameters for enqueueing a test-data generation run.
type GenerateTestdataInput struct {
	Pattern string
	Count   int
	Seed    int64
	Clean   bool
	ActorID string
}

// GenerateTestdataOutput summarizes a newly enqueued test-data generation job and batch.
type GenerateTestdataOutput struct {
	JobID   string `json:"job_id"`
	BatchID string `json:"batch_id"`
	Status  string `json:"status"`
}

// TestdataJobView represents an asynchronous generation job's current status and progress.
type TestdataJobView struct {
	ID          string
	Type        string
	Status      string
	Progress    map[string]any
	Error       *string
	CreatedAt   time.Time
	StartedAt   *time.Time
	CompletedAt *time.Time
}

// TestdataBatchView represents a single test-data generation batch ledger record.
type TestdataBatchView struct {
	ID             string
	JobID          *string
	Pattern        string
	Seed           int64
	RequestedCount int
	Counts         map[string]int
	Status         string
	CreatedAt      time.Time
	CompletedAt    *time.Time
}
