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
	"github.com/isobekeito/safearea/internal/infrastructure/external"
	"github.com/isobekeito/safearea/internal/infrastructure/persistence"
	"github.com/isobekeito/safearea/internal/usecase"
)

func main() {
	// フラグのパース
	dryRun := flag.Bool("dry-run", false, "DBに保存せずシミュレーション実行")
	limit := flag.Int("limit", 0, "取得件数上限（0は無制限）")
	pageSize := flag.Int("page-size", 1000, "1リクエストあたりの取得件数")
	batchSize := flag.Int("batch-size", 100, "1バッチあたりのDB保存件数")
	flag.Parse()

	// ロガー設定
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	slog.Info("starting disaster import batch",
		"dry_run", *dryRun,
		"limit", *limit,
		"page_size", *pageSize,
		"batch_size", *batchSize,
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
	if err := run(ctx, *dryRun, *limit, *pageSize, *batchSize); err != nil {
		slog.Error("batch failed", "error", err)
		os.Exit(1)
	}

	slog.Info("batch completed successfully")
}

func run(ctx context.Context, dryRun bool, limit, pageSize, batchSize int) error {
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

	// クライアント作成
	client := external.NewBosaiClient()

	// インポーターオプション設定
	opts := []batch.ImporterOption{
		batch.WithDryRun(dryRun),
		batch.WithPageSize(pageSize),
		batch.WithBatchSize(batchSize),
	}
	if limit > 0 {
		opts = append(opts, batch.WithLimit(limit))
	}

	// インポーター作成・実行
	importer := batch.NewDisasterImporter(client, disasterUseCase, opts...)
	result, err := importer.Run(ctx)
	if err != nil {
		return fmt.Errorf("import failed: %w", err)
	}

	// 結果表示
	slog.Info("import result",
		"total_fetched", result.TotalFetched,
		"total_disasters", result.TotalConverted,
		"total_areas", result.TotalAreas,
		"total_saved", result.TotalSaved,
		"total_skipped", result.TotalSkipped,
		"total_errors", result.TotalErrors,
		"duration", result.Duration.String(),
	)

	return nil
}
