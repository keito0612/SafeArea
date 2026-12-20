package batch

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"
)

// mockJob はテスト用のモックジョブ
type mockJob struct {
	name     string
	result   *JobResult
	err      error
	duration time.Duration
}

func (m *mockJob) Name() string {
	return m.name
}

func (m *mockJob) Run(ctx context.Context) (*JobResult, error) {
	if m.duration > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(m.duration):
		}
	}
	return m.result, m.err
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestOrchestrator_Run_Sequential_Success(t *testing.T) {
	config := DefaultOrchestratorConfig()
	orchestrator := NewOrchestrator(config, testLogger())

	job1 := &mockJob{
		name: "job1",
		result: &JobResult{
			JobName:      "job1",
			Success:      true,
			TotalRecords: 10,
			SavedRecords: 10,
		},
	}
	job2 := &mockJob{
		name: "job2",
		result: &JobResult{
			JobName:      "job2",
			Success:      true,
			TotalRecords: 20,
			SavedRecords: 20,
		},
	}

	orchestrator.AddJob(job1)
	orchestrator.AddJob(job2)

	result := orchestrator.Run(context.Background())

	if !result.Success {
		t.Error("expected success")
	}
	if result.TotalJobs != 2 {
		t.Errorf("expected 2 total jobs, got %d", result.TotalJobs)
	}
	if result.SuccessJobs != 2 {
		t.Errorf("expected 2 success jobs, got %d", result.SuccessJobs)
	}
	if result.FailedJobs != 0 {
		t.Errorf("expected 0 failed jobs, got %d", result.FailedJobs)
	}
	if len(result.JobResults) != 2 {
		t.Errorf("expected 2 results, got %d", len(result.JobResults))
	}
}

func TestOrchestrator_Run_ContinueOnError(t *testing.T) {
	config := DefaultOrchestratorConfig()
	config.ContinueOnError = true
	orchestrator := NewOrchestrator(config, testLogger())

	job1 := &mockJob{
		name: "job1",
		err:  errors.New("job1 failed"),
	}
	job2 := &mockJob{
		name: "job2",
		result: &JobResult{
			JobName:      "job2",
			Success:      true,
			TotalRecords: 20,
			SavedRecords: 20,
		},
	}

	orchestrator.AddJob(job1)
	orchestrator.AddJob(job2)

	result := orchestrator.Run(context.Background())

	if result.Success {
		t.Error("expected failure")
	}
	if result.SuccessJobs != 1 {
		t.Errorf("expected 1 success job, got %d", result.SuccessJobs)
	}
	if result.FailedJobs != 1 {
		t.Errorf("expected 1 failed job, got %d", result.FailedJobs)
	}
}

func TestOrchestrator_Run_StopOnError(t *testing.T) {
	config := DefaultOrchestratorConfig()
	config.ContinueOnError = false
	orchestrator := NewOrchestrator(config, testLogger())

	job1 := &mockJob{
		name: "job1",
		err:  errors.New("job1 failed"),
	}
	job2 := &mockJob{
		name: "job2",
		result: &JobResult{
			JobName:      "job2",
			Success:      true,
			TotalRecords: 20,
			SavedRecords: 20,
		},
	}

	orchestrator.AddJob(job1)
	orchestrator.AddJob(job2)

	result := orchestrator.Run(context.Background())

	// job2は実行されない
	if len(result.JobResults) != 1 {
		t.Errorf("expected 1 result (job2 should not run), got %d", len(result.JobResults))
	}
}

func TestOrchestrator_RunSingleJob_NotFound(t *testing.T) {
	config := DefaultOrchestratorConfig()
	orchestrator := NewOrchestrator(config, testLogger())

	result := orchestrator.RunSingleJob(context.Background(), "nonexistent")
	if result.ErrorMessage == "" {
		t.Fatal("expected error for nonexistent job")
	}
}

func TestOrchestrator_RunSingleJob_Success(t *testing.T) {
	config := DefaultOrchestratorConfig()
	orchestrator := NewOrchestrator(config, testLogger())

	job := &mockJob{
		name: "test_job",
		result: &JobResult{
			JobName:      "test_job",
			Success:      true,
			TotalRecords: 100,
			SavedRecords: 100,
		},
	}
	orchestrator.AddJob(job)

	result := orchestrator.RunSingleJob(context.Background(), "test_job")

	if !result.Success {
		t.Error("expected success")
	}
	if result.SuccessJobs != 1 {
		t.Errorf("expected 1 success job, got %d", result.SuccessJobs)
	}
}

func TestOrchestrator_Timeout(t *testing.T) {
	config := DefaultOrchestratorConfig()
	config.Timeout = 100 * time.Millisecond
	orchestrator := NewOrchestrator(config, testLogger())

	job := &mockJob{
		name:     "slow_job",
		duration: 1 * time.Second,
		result: &JobResult{
			Success: true,
		},
	}
	orchestrator.AddJob(job)

	result := orchestrator.Run(context.Background())
	if result.Success {
		t.Fatal("expected failure due to timeout")
	}
	if result.FailedJobs != 1 {
		t.Errorf("expected 1 failed job, got %d", result.FailedJobs)
	}
}

func TestOrchestrator_ListJobs(t *testing.T) {
	config := DefaultOrchestratorConfig()
	orchestrator := NewOrchestrator(config, testLogger())

	orchestrator.AddJob(&mockJob{name: "job1"})
	orchestrator.AddJob(&mockJob{name: "job2"})
	orchestrator.AddJob(&mockJob{name: "job3"})

	jobs := orchestrator.ListJobs()
	if len(jobs) != 3 {
		t.Errorf("expected 3 jobs, got %d", len(jobs))
	}
}

func TestOrchestrator_Parallel(t *testing.T) {
	config := DefaultOrchestratorConfig()
	config.Parallel = true
	orchestrator := NewOrchestrator(config, testLogger())

	job1 := &mockJob{
		name:     "job1",
		duration: 50 * time.Millisecond,
		result: &JobResult{
			JobName:      "job1",
			Success:      true,
			TotalRecords: 10,
			SavedRecords: 10,
		},
	}
	job2 := &mockJob{
		name:     "job2",
		duration: 50 * time.Millisecond,
		result: &JobResult{
			JobName:      "job2",
			Success:      true,
			TotalRecords: 20,
			SavedRecords: 20,
		},
	}

	orchestrator.AddJob(job1)
	orchestrator.AddJob(job2)

	start := time.Now()
	result := orchestrator.Run(context.Background())
	elapsed := time.Since(start)

	if !result.Success {
		t.Error("expected success")
	}
	if result.TotalJobs != 2 {
		t.Errorf("expected 2 total jobs, got %d", result.TotalJobs)
	}

	// 並列実行なら100ms以下で完了するはず
	if elapsed > 150*time.Millisecond {
		t.Errorf("expected parallel execution to complete faster, took %v", elapsed)
	}
}

func TestJobResult_NewJobResult(t *testing.T) {
	result := NewJobResult("test")

	if result.JobName != "test" {
		t.Errorf("expected job name 'test', got '%s'", result.JobName)
	}
	if result.Success {
		t.Error("expected initial success to be false")
	}
}

func TestJobResult_MarkSuccess(t *testing.T) {
	result := NewJobResult("test")
	result.MarkSuccess("completed successfully")

	if !result.Success {
		t.Error("expected success")
	}
	if result.Message != "completed successfully" {
		t.Errorf("expected message 'completed successfully', got '%s'", result.Message)
	}
}

func TestJobResult_MarkFailure(t *testing.T) {
	result := NewJobResult("test")
	result.MarkFailure("something went wrong")

	if result.Success {
		t.Error("expected failure")
	}
	if result.Message != "something went wrong" {
		t.Errorf("expected message 'something went wrong', got '%s'", result.Message)
	}
}

func TestJobResult_AddError(t *testing.T) {
	result := NewJobResult("test")
	result.AddError("error 1")
	result.AddError("error 2")

	if result.ErrorCount != 2 {
		t.Errorf("expected 2 errors, got %d", result.ErrorCount)
	}
	if len(result.Errors) != 2 {
		t.Errorf("expected 2 error messages, got %d", len(result.Errors))
	}
}
