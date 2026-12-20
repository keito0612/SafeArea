package batch

import (
	"context"
	"time"
)

// BatchJob defines the interface for batch processing jobs
type BatchJob interface {
	// Name returns the job name for logging and identification
	Name() string
	// Run executes the batch job and returns the result
	Run(ctx context.Context) (*JobResult, error)
}

// JobResult contains the result of a batch job execution
type JobResult struct {
	JobName      string        `json:"job_name"`
	Success      bool          `json:"success"`
	TotalRecords int           `json:"total_records"`
	SavedRecords int           `json:"saved_records"`
	ErrorCount   int           `json:"error_count"`
	Duration     time.Duration `json:"duration"`
	Message      string        `json:"message"`
	Errors       []string      `json:"errors,omitempty"`
}

// NewJobResult creates a new JobResult with the given job name
func NewJobResult(jobName string) *JobResult {
	return &JobResult{
		JobName: jobName,
		Errors:  []string{},
	}
}

// MarkSuccess marks the job as successful
func (r *JobResult) MarkSuccess(message string) {
	r.Success = true
	r.Message = message
}

// MarkFailure marks the job as failed
func (r *JobResult) MarkFailure(message string) {
	r.Success = false
	r.Message = message
}

// AddError adds an error message to the result
func (r *JobResult) AddError(err string) {
	r.Errors = append(r.Errors, err)
	r.ErrorCount++
}
