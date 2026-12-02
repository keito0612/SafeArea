package batch

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	dto "github.com/isobekeito/safearea/internal/dto/external"
	"github.com/isobekeito/safearea/internal/infrastructure/external"
	"github.com/isobekeito/safearea/internal/usecase"
)

const (
	defaultPageSize  = 1000
	defaultBatchSize = 100
)

// ImportResult はインポート結果を表す
type ImportResult struct {
	TotalFetched   int           // APIから取得した総数
	TotalConverted int           // 変換成功した災害数（重複除去後）
	TotalAreas     int           // 保存した被災地域数
	TotalSaved     int           // DB保存成功した災害数
	TotalSkipped   int           // スキップした数
	TotalErrors    int           // エラー数
	Duration       time.Duration // 処理時間
}

// ImporterOption はDisasterImporterのオプション
type ImporterOption func(*DisasterImporter)

// WithPageSize はページサイズを設定する
func WithPageSize(size int) ImporterOption {
	return func(i *DisasterImporter) {
		i.pageSize = size
	}
}

// WithBatchSize はバッチサイズを設定する
func WithBatchSize(size int) ImporterOption {
	return func(i *DisasterImporter) {
		i.batchSize = size
	}
}

// WithLimit は取得上限を設定する
func WithLimit(limit int) ImporterOption {
	return func(i *DisasterImporter) {
		i.limit = limit
	}
}

// WithDryRun はドライランモードを設定する
func WithDryRun(dryRun bool) ImporterOption {
	return func(i *DisasterImporter) {
		i.dryRun = dryRun
	}
}

// DisasterImporter は災害データのインポーターを表す
type DisasterImporter struct {
	client          external.BosaiClient
	disasterUseCase usecase.DisasterUseCase
	converter       *DisasterConverter
	pageSize        int
	batchSize       int
	limit           int
	dryRun          bool
}

// NewDisasterImporter はDisasterImporterの新しいインスタンスを作成する
func NewDisasterImporter(
	client external.BosaiClient,
	disasterUseCase usecase.DisasterUseCase,
	opts ...ImporterOption,
) *DisasterImporter {
	i := &DisasterImporter{
		client:          client,
		disasterUseCase: disasterUseCase,
		converter:       NewDisasterConverter(),
		pageSize:        defaultPageSize,
		batchSize:       defaultBatchSize,
		limit:           0, // 0は無制限
		dryRun:          false,
	}

	for _, opt := range opts {
		opt(i)
	}

	return i
}

// Run はインポート処理を実行する
func (i *DisasterImporter) Run(ctx context.Context) (*ImportResult, error) {
	startTime := time.Now()
	result := &ImportResult{}
	i.logStart()

	offset := 0
	for {
		if err := i.checkContext(ctx); err != nil {
			return nil, err
		}

		pageSize := i.calculatePageSize(result.TotalFetched)
		if pageSize <= 0 {
			break
		}

		fetchedCount, done, err := i.processPage(ctx, offset, pageSize, result)
		if err != nil {
			return nil, err
		}
		if done {
			break
		}

		offset += fetchedCount
	}

	result.Duration = time.Since(startTime)
	i.logCompletion(result)
	return result, nil
}

// checkContext はコンテキストのキャンセルをチェックする
func (i *DisasterImporter) checkContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("import cancelled: %w", ctx.Err())
	default:
		return nil
	}
}

// calculatePageSize は取得するページサイズを計算する
func (i *DisasterImporter) calculatePageSize(totalFetched int) int {
	pageSize := i.pageSize
	if i.limit > 0 && totalFetched+pageSize > i.limit {
		pageSize = i.limit - totalFetched
	}
	return pageSize
}

// processPage は1ページ分のデータを取得・変換・保存する
// 戻り値: fetchedCount（取得件数）, done（終了フラグ）, error
func (i *DisasterImporter) processPage(ctx context.Context, offset, pageSize int, result *ImportResult) (int, bool, error) {
	slog.Info("fetching page", "offset", offset, "page_size", pageSize)

	// APIからデータ取得
	resp, err := i.client.FetchDisasters(ctx, offset, pageSize)
	if err != nil {
		return 0, false, fmt.Errorf("failed to fetch disasters at offset %d: %w", offset, err)
	}

	if len(resp.Features) == 0 {
		slog.Info("no more data to fetch")
		return 0, true, nil
	}

	fetchedCount := len(resp.Features)
	result.TotalFetched += fetchedCount

	// データ変換・保存
	i.convertAndSave(ctx, resp, result)

	// 終了判定
	if i.shouldStop(result.TotalFetched, fetchedCount, pageSize) {
		return fetchedCount, true, nil
	}

	return fetchedCount, false, nil
}

// convertAndSave はデータを変換して保存する
func (i *DisasterImporter) convertAndSave(ctx context.Context, resp *dto.BosaiDisasterResponse, result *ImportResult) {
	// データ変換（災害IDでグループ化）
	disastersWithAreas := i.converter.Convert(resp)
	result.TotalConverted += len(disastersWithAreas)

	// 被災地域数をカウント
	totalAreas := i.countAreas(disastersWithAreas)

	// スキップ数を計算
	skipped := len(resp.Features) - len(disastersWithAreas)
	if skipped < 0 {
		skipped = 0
	}
	result.TotalSkipped += skipped

	slog.Info("converted disasters",
		"fetched", len(resp.Features),
		"disasters", len(disastersWithAreas),
		"areas", totalAreas,
		"skipped", skipped,
	)

	// DB保存
	if !i.dryRun && len(disastersWithAreas) > 0 {
		saved, areas, errors := i.saveDisasters(ctx, disastersWithAreas)
		result.TotalSaved += saved
		result.TotalAreas += areas
		result.TotalErrors += errors
	} else if i.dryRun {
		slog.Info("dry run mode - skipping DB save",
			"would_save_disasters", len(disastersWithAreas),
			"would_save_areas", totalAreas,
		)
		result.TotalSaved += len(disastersWithAreas)
		result.TotalAreas += totalAreas
	}
}

// countAreas は被災地域数をカウントする
func (i *DisasterImporter) countAreas(disastersWithAreas []*DisasterWithAreas) int {
	total := 0
	for _, dwa := range disastersWithAreas {
		total += len(dwa.Areas)
	}
	return total
}

// shouldStop は処理を終了すべきか判定する
func (i *DisasterImporter) shouldStop(totalFetched, fetchedCount, pageSize int) bool {
	// 上限チェック
	if i.limit > 0 && totalFetched >= i.limit {
		slog.Info("reached limit", "limit", i.limit)
		return true
	}
	// 最終ページチェック
	if fetchedCount < pageSize {
		return true
	}
	return false
}

// logStart は開始ログを出力する
func (i *DisasterImporter) logStart() {
	slog.Info("starting disaster import",
		"page_size", i.pageSize,
		"batch_size", i.batchSize,
		"limit", i.limit,
		"dry_run", i.dryRun,
	)
}

// logCompletion は完了ログを出力する
func (i *DisasterImporter) logCompletion(result *ImportResult) {
	slog.Info("import completed",
		"total_fetched", result.TotalFetched,
		"total_disasters", result.TotalConverted,
		"total_areas", result.TotalAreas,
		"total_saved", result.TotalSaved,
		"total_skipped", result.TotalSkipped,
		"total_errors", result.TotalErrors,
		"duration", result.Duration,
	)
}

// saveDisasters は災害データをUseCaseを通じて保存する
func (i *DisasterImporter) saveDisasters(ctx context.Context, disastersWithAreas []*DisasterWithAreas) (saved, areas, errors int) {
	for _, dwa := range disastersWithAreas {
		if err := i.disasterUseCase.CreateDisasterWithAreas(ctx, dwa.Disaster, dwa.Areas); err != nil {
			slog.Error("failed to save disaster with areas",
				"disaster_name", dwa.Disaster.Name,
				"error", err,
			)
			errors++
			continue
		}

		saved++
		areas += len(dwa.Areas)
		slog.Debug("saved disaster with areas",
			"disaster_name", dwa.Disaster.Name,
			"areas_count", len(dwa.Areas),
		)
	}

	return saved, areas, errors
}
