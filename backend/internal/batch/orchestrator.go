package batch

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// OrchestratorConfig contains configuration for the batch orchestrator
type OrchestratorConfig struct {
	ContinueOnError bool
	Timeout         time.Duration
	Parallel        bool
}

// DefaultOrchestratorConfig returns the default configuration
func DefaultOrchestratorConfig() OrchestratorConfig {
	return OrchestratorConfig{
		ContinueOnError: true,
		Timeout:         60 * time.Minute,
		Parallel:        false,
	}
}

// Orchestrator manages and executes batch jobs
type Orchestrator struct {
	config OrchestratorConfig
	jobs   []BatchJob
	logger *slog.Logger
}

// NewOrchestrator creates a new batch orchestrator
func NewOrchestrator(config OrchestratorConfig, logger *slog.Logger) *Orchestrator {
	if logger == nil {
		logger = slog.Default()
	}
	return &Orchestrator{
		config: config,
		jobs:   []BatchJob{},
		logger: logger,
	}
}

// AddJob adds a job to the orchestrator
func (o *Orchestrator) AddJob(job BatchJob) {
	o.jobs = append(o.jobs, job)
}

// OrchestratorResult contains the results of all jobs
type OrchestratorResult struct {
	Success      bool          `json:"success"`
	TotalJobs    int           `json:"total_jobs"`
	SuccessJobs  int           `json:"success_jobs"`
	FailedJobs   int           `json:"failed_jobs"`
	Duration     time.Duration `json:"duration"`
	JobResults   []*JobResult  `json:"job_results"`
	ErrorMessage string        `json:"error_message,omitempty"`
}

// Run executes all registered jobs
func (o *Orchestrator) Run(ctx context.Context) *OrchestratorResult {
	startTime := time.Now()
	result := &OrchestratorResult{
		TotalJobs:  len(o.jobs),
		JobResults: make([]*JobResult, 0, len(o.jobs)),
	}

	if len(o.jobs) == 0 {
		result.Success = true
		result.Duration = time.Since(startTime)
		return result
	}

	ctx, cancel := context.WithTimeout(ctx, o.config.Timeout)
	defer cancel()

	o.logger.Info("Starting batch orchestrator",
		slog.Int("total_jobs", len(o.jobs)),
		slog.Bool("parallel", o.config.Parallel),
		slog.Duration("timeout", o.config.Timeout),
	)

	if o.config.Parallel {
		result.JobResults = o.runParallel(ctx)
	} else {
		result.JobResults = o.runSequential(ctx)
	}

	for _, jr := range result.JobResults {
		if jr.Success {
			result.SuccessJobs++
		} else {
			result.FailedJobs++
		}
	}

	result.Success = result.FailedJobs == 0
	result.Duration = time.Since(startTime)

	o.logger.Info("Batch orchestrator completed",
		slog.Bool("success", result.Success),
		slog.Int("success_jobs", result.SuccessJobs),
		slog.Int("failed_jobs", result.FailedJobs),
		slog.Duration("duration", result.Duration),
	)

	return result
}

func (o *Orchestrator) runSequential(ctx context.Context) []*JobResult {
	results := make([]*JobResult, 0, len(o.jobs))

	for _, job := range o.jobs {
		select {
		case <-ctx.Done():
			jr := NewJobResult(job.Name())
			jr.MarkFailure("context cancelled")
			results = append(results, jr)
			if !o.config.ContinueOnError {
				return results
			}
			continue
		default:
		}

		jr := o.executeJob(ctx, job)
		results = append(results, jr)

		if !jr.Success && !o.config.ContinueOnError {
			o.logger.Error("Stopping orchestrator due to job failure",
				slog.String("job", job.Name()),
			)
			return results
		}
	}

	return results
}

func (o *Orchestrator) runParallel(ctx context.Context) []*JobResult {
	results := make([]*JobResult, len(o.jobs))
	var wg sync.WaitGroup

	for i, job := range o.jobs {
		wg.Add(1)
		go func(idx int, j BatchJob) {
			defer wg.Done()
			results[idx] = o.executeJob(ctx, j)
		}(i, job)
	}

	wg.Wait()
	return results
}

func (o *Orchestrator) executeJob(ctx context.Context, job BatchJob) *JobResult {
	startTime := time.Now()

	o.logger.Info("Starting job",
		slog.String("job", job.Name()),
	)

	result, err := job.Run(ctx)
	if result == nil {
		result = NewJobResult(job.Name())
	}

	result.Duration = time.Since(startTime)

	if err != nil {
		result.MarkFailure(fmt.Sprintf("job failed: %v", err))
		o.logger.Error("Job failed",
			slog.String("job", job.Name()),
			slog.String("error", err.Error()),
			slog.Duration("duration", result.Duration),
		)
	} else if result.Success {
		o.logger.Info("Job completed successfully",
			slog.String("job", job.Name()),
			slog.Int("saved_records", result.SavedRecords),
			slog.Duration("duration", result.Duration),
		)
	} else {
		o.logger.Warn("Job completed with issues",
			slog.String("job", job.Name()),
			slog.String("message", result.Message),
			slog.Int("error_count", result.ErrorCount),
			slog.Duration("duration", result.Duration),
		)
	}

	return result
}

// RunSingleJob runs a single job by name
func (o *Orchestrator) RunSingleJob(ctx context.Context, jobName string) *OrchestratorResult {
	startTime := time.Now()
	result := &OrchestratorResult{
		TotalJobs:  1,
		JobResults: make([]*JobResult, 0, 1),
	}

	var targetJob BatchJob
	for _, job := range o.jobs {
		if job.Name() == jobName {
			targetJob = job
			break
		}
	}

	if targetJob == nil {
		result.ErrorMessage = fmt.Sprintf("job not found: %s", jobName)
		result.Duration = time.Since(startTime)
		return result
	}

	ctx, cancel := context.WithTimeout(ctx, o.config.Timeout)
	defer cancel()

	jr := o.executeJob(ctx, targetJob)
	result.JobResults = append(result.JobResults, jr)

	if jr.Success {
		result.SuccessJobs = 1
		result.Success = true
	} else {
		result.FailedJobs = 1
	}

	result.Duration = time.Since(startTime)
	return result
}

// ListJobs returns the names of all registered jobs
func (o *Orchestrator) ListJobs() []string {
	names := make([]string, len(o.jobs))
	for i, job := range o.jobs {
		names[i] = job.Name()
	}
	return names
}
