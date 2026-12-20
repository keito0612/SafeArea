package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"app/internal/batch"
	"app/internal/infrastructure/external"
)

const (
	// ローカル環境: 10分間隔
	localInterval = 10 * time.Minute
	// 本番環境: 1ヶ月間隔（約30日）
	productionInterval = 30 * 24 * time.Hour
)

func main() {
	var (
		jobName   string
		dryRun    bool
		parallel  bool
		listJobs  bool
		scheduler bool
	)

	flag.StringVar(&jobName, "job", "", "Run a specific job by name (optional)")
	flag.BoolVar(&dryRun, "dry-run", false, "Run in dry-run mode without making changes")
	flag.BoolVar(&parallel, "parallel", false, "Run jobs in parallel")
	flag.BoolVar(&listJobs, "list", false, "List all available jobs")
	flag.BoolVar(&scheduler, "scheduler", false, "Run in scheduler mode (periodic execution)")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	config := batch.DefaultOrchestratorConfig()

	if envContinue := os.Getenv("BATCH_CONTINUE_ON_ERROR"); envContinue != "" {
		config.ContinueOnError, _ = strconv.ParseBool(envContinue)
	}

	if envTimeout := os.Getenv("BATCH_TIMEOUT_MINUTES"); envTimeout != "" {
		if minutes, err := strconv.Atoi(envTimeout); err == nil {
			config.Timeout = time.Duration(minutes) * time.Minute
		}
	}

	config.Parallel = parallel

	orchestrator := createOrchestrator(config, dryRun, logger)

	if listJobs {
		jobs := orchestrator.ListJobs()
		fmt.Println("Available jobs:")
		if len(jobs) == 0 {
			fmt.Println("  (no jobs registered)")
		} else {
			for _, name := range jobs {
				fmt.Printf("  - %s\n", name)
			}
		}
		return
	}

	if scheduler {
		runScheduler(orchestrator, jobName, dryRun, parallel, logger)
		return
	}

	// 単発実行
	runOnce(orchestrator, jobName, dryRun, parallel, logger)
}

func createOrchestrator(config batch.OrchestratorConfig, dryRun bool, logger *slog.Logger) *batch.Orchestrator {
	orchestrator := batch.NewOrchestrator(config, logger)

	// Register J-SHIS importer
	jshisConfig := batch.DefaultJSHISImporterConfig()
	jshisConfig.DryRun = dryRun
	if meshCodes := os.Getenv("JSHIS_MESHCODES"); meshCodes != "" {
		jshisConfig.MeshCodes = strings.Split(meshCodes, ",")
	}
	jshisClient := external.NewJSHISClient(external.JSHISClientConfigFromEnv())
	orchestrator.AddJob(batch.NewJSHISImporter(jshisConfig, jshisClient, logger))

	// Register Hazardmap importer
	hazardmapConfig := batch.DefaultHazardmapImporterConfig()
	hazardmapConfig.DryRun = dryRun
	if meshCodes := os.Getenv("HAZARDMAP_MESHCODES"); meshCodes != "" {
		hazardmapConfig.MeshCodes = strings.Split(meshCodes, ",")
	}
	hazardmapClient := external.NewHazardmapClient(external.HazardmapClientConfigFromEnv())
	orchestrator.AddJob(batch.NewHazardmapImporter(hazardmapConfig, hazardmapClient, logger))

	// Register Risk data merger
	mergerConfig := batch.DefaultRiskDataMergerConfig()
	mergerConfig.DryRun = dryRun
	orchestrator.AddJob(batch.NewRiskDataMerger(mergerConfig, logger))

	return orchestrator
}

func getScheduleInterval() time.Duration {
	env := os.Getenv("ENV")

	// カスタム間隔が指定されている場合
	if customInterval := os.Getenv("BATCH_INTERVAL_MINUTES"); customInterval != "" {
		if minutes, err := strconv.Atoi(customInterval); err == nil {
			return time.Duration(minutes) * time.Minute
		}
	}

	switch env {
	case "production", "prod":
		return productionInterval
	default:
		// local, development, または未設定の場合
		return localInterval
	}
}

func runScheduler(orchestrator *batch.Orchestrator, jobName string, dryRun, parallel bool, logger *slog.Logger) {
	interval := getScheduleInterval()
	env := os.Getenv("ENV")
	if env == "" {
		env = "local"
	}

	logger.Info("Starting batch scheduler",
		slog.String("env", env),
		slog.Duration("interval", interval),
		slog.Bool("dry_run", dryRun),
		slog.String("job", jobName),
		slog.Bool("parallel", parallel),
	)

	// シグナルハンドリング
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 初回実行
	logger.Info("Running initial batch execution")
	executeAndLog(orchestrator, jobName, logger)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			logger.Info("Scheduled batch execution starting",
				slog.Time("time", time.Now()),
			)
			executeAndLog(orchestrator, jobName, logger)

		case sig := <-sigChan:
			logger.Info("Received signal, shutting down scheduler",
				slog.String("signal", sig.String()),
			)
			return
		}
	}
}

func executeAndLog(orchestrator *batch.Orchestrator, jobName string, logger *slog.Logger) {
	ctx := context.Background()

	var result *batch.OrchestratorResult
	if jobName != "" {
		result = orchestrator.RunSingleJob(ctx, jobName)
	} else {
		result = orchestrator.Run(ctx)
	}

	if result.Success {
		logger.Info("Batch execution completed successfully",
			slog.Int("total_jobs", result.TotalJobs),
			slog.Int("success_jobs", result.SuccessJobs),
			slog.Duration("duration", result.Duration),
		)
	} else {
		logger.Error("Batch execution failed",
			slog.Int("total_jobs", result.TotalJobs),
			slog.Int("failed_jobs", result.FailedJobs),
			slog.String("error", result.ErrorMessage),
			slog.Duration("duration", result.Duration),
		)
	}
}

func runOnce(orchestrator *batch.Orchestrator, jobName string, dryRun, parallel bool, logger *slog.Logger) {
	ctx := context.Background()

	logger.Info("Starting batch processing",
		slog.Bool("dry_run", dryRun),
		slog.String("job", jobName),
		slog.Bool("parallel", parallel),
	)

	var result *batch.OrchestratorResult
	if jobName != "" {
		result = orchestrator.RunSingleJob(ctx, jobName)
	} else {
		result = orchestrator.Run(ctx)
	}

	output, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(output))

	if !result.Success {
		os.Exit(1)
	}
}
