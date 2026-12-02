package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/isobekeito/safearea/internal/batch"
	"github.com/isobekeito/safearea/internal/infrastructure/persistence"
	"github.com/isobekeito/safearea/internal/usecase"
)

func main() {
	// フラグのパース
	dryRun := flag.Bool("dry-run", false, "DBに保存せずシミュレーション実行")
	filePath := flag.String("file", "db/seeds/disasters.csv", "CSVファイルパス")
	flag.Parse()

	// ロガー設定
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	slog.Info("starting CSV import batch",
		"dry_run", *dryRun,
		"file", *filePath,
	)

	// コンテキスト設定（シグナルハンドリング）
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		slog.Info("received signal, cancelling...", "signal", sig)
		cancel()
	}()

	// 実行
	if err := run(ctx, *dryRun, *filePath); err != nil {
		slog.Error("batch failed", "error", err)
		os.Exit(1)
	}

	slog.Info("batch completed successfully")
}

func run(ctx context.Context, dryRun bool, filePath string) error {
	// UseCase設定（ドライラン時はnil）
	var disasterUseCase usecase.DisasterUseCase
	if !dryRun {
		db, err := persistence.InitDB()
		if err != nil {
			return fmt.Errorf("failed to initialize database: %w", err)
		}
		defer persistence.CloseDB()

		repo := persistence.NewDisasterRepository(db)
		disasterUseCase = usecase.NewDisasterUseCase(repo)
	}

	// インポーター作成・実行
	importer := batch.NewCSVImporter(disasterUseCase, dryRun)
	result, err := importer.Run(ctx, filePath)
	if err != nil {
		return fmt.Errorf("import failed: %w", err)
	}

	// 結果表示
	slog.Info("import result",
		"total_records", result.TotalFetched,
		"total_disasters", result.TotalConverted,
		"total_areas", result.TotalAreas,
		"total_saved", result.TotalSaved,
		"total_errors", result.TotalErrors,
		"duration", result.Duration.String(),
	)

	return nil
}
