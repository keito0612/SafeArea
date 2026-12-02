package batch

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/isobekeito/safearea/internal/domain/model"
	"github.com/isobekeito/safearea/internal/usecase"
)

// CSVRecord はCSVの1行を表す
type CSVRecord struct {
	DisasterID     int64
	DisasterName   string
	DisasterType   string
	Year           int
	PrefectureCode string
	CityName       string
	Damage         string
}

// CSVImporter はCSVファイルから災害データをインポートする
type CSVImporter struct {
	disasterUseCase usecase.DisasterUseCase
	dryRun          bool
}

// NewCSVImporter はCSVImporterの新しいインスタンスを作成する
func NewCSVImporter(disasterUseCase usecase.DisasterUseCase, dryRun bool) *CSVImporter {
	return &CSVImporter{
		disasterUseCase: disasterUseCase,
		dryRun:          dryRun,
	}
}

// Run はCSVファイルからインポートを実行する
func (i *CSVImporter) Run(ctx context.Context, filePath string) (*ImportResult, error) {
	startTime := time.Now()
	result := &ImportResult{}

	slog.Info("starting CSV import", "file", filePath, "dry_run", i.dryRun)

	// CSVファイルを開く
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer file.Close()

	// CSVをパース
	records, err := i.parseCSV(file)
	if err != nil {
		return nil, fmt.Errorf("failed to parse CSV: %w", err)
	}

	result.TotalFetched = len(records)
	slog.Info("parsed CSV records", "count", len(records))

	// 災害IDでグループ化
	disastersWithAreas := i.groupByDisasterID(records)
	result.TotalConverted = len(disastersWithAreas)

	// 被災地域数をカウント
	for _, dwa := range disastersWithAreas {
		result.TotalAreas += len(dwa.Areas)
	}

	slog.Info("grouped disasters", "disasters", len(disastersWithAreas), "areas", result.TotalAreas)

	// DB保存
	if !i.dryRun {
		for _, dwa := range disastersWithAreas {
			if err := i.disasterUseCase.CreateDisasterWithAreas(ctx, dwa.Disaster, dwa.Areas); err != nil {
				slog.Error("failed to save disaster", "name", dwa.Disaster.Name, "error", err)
				result.TotalErrors++
				continue
			}
			result.TotalSaved++
		}
	} else {
		slog.Info("dry run mode - skipping DB save")
		result.TotalSaved = len(disastersWithAreas)
	}

	result.Duration = time.Since(startTime)

	slog.Info("CSV import completed",
		"total_records", result.TotalFetched,
		"total_disasters", result.TotalConverted,
		"total_areas", result.TotalAreas,
		"total_saved", result.TotalSaved,
		"total_errors", result.TotalErrors,
		"duration", result.Duration,
	)

	return result, nil
}

// parseCSV はCSVファイルをパースする
func (i *CSVImporter) parseCSV(r io.Reader) ([]CSVRecord, error) {
	reader := csv.NewReader(r)

	// ヘッダーをスキップ
	_, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read header: %w", err)
	}

	var records []CSVRecord
	lineNum := 1

	for {
		lineNum++
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read line %d: %w", lineNum, err)
		}

		if len(row) < 7 {
			slog.Warn("skipping invalid row", "line", lineNum, "columns", len(row))
			continue
		}

		disasterID, err := strconv.ParseInt(row[0], 10, 64)
		if err != nil {
			slog.Warn("skipping row with invalid disaster_id", "line", lineNum, "value", row[0])
			continue
		}

		year, err := strconv.Atoi(row[3])
		if err != nil {
			slog.Warn("skipping row with invalid year", "line", lineNum, "value", row[3])
			continue
		}

		records = append(records, CSVRecord{
			DisasterID:     disasterID,
			DisasterName:   row[1],
			DisasterType:   row[2],
			Year:           year,
			PrefectureCode: row[4],
			CityName:       row[5],
			Damage:         row[6],
		})
	}

	return records, nil
}

// groupByDisasterID は災害IDでグループ化する
func (i *CSVImporter) groupByDisasterID(records []CSVRecord) []*DisasterWithAreas {
	disasterMap := make(map[int64]*DisasterWithAreas)

	for _, rec := range records {
		if _, exists := disasterMap[rec.DisasterID]; !exists {
			disasterMap[rec.DisasterID] = &DisasterWithAreas{
				Disaster: &model.Disaster{
					Type:           convertDisasterType(rec.DisasterType),
					Name:           rec.DisasterName,
					Year:           rec.Year,
					PrefectureCode: rec.PrefectureCode,
				},
				Areas: []*model.DisasterArea{},
			}
		}

		disasterMap[rec.DisasterID].Areas = append(disasterMap[rec.DisasterID].Areas, &model.DisasterArea{
			CityName:      rec.CityName,
			DamageSummary: rec.Damage,
		})
	}

	result := make([]*DisasterWithAreas, 0, len(disasterMap))
	for _, dwa := range disasterMap {
		result = append(result, dwa)
	}

	return result
}

// convertDisasterType は災害種別を変換する
func convertDisasterType(typeStr string) model.DisasterType {
	switch typeStr {
	case "地震":
		return model.DisasterTypeEarthquake
	case "津波":
		return model.DisasterTypeTsunami
	case "洪水", "水害":
		return model.DisasterTypeFlood
	case "土砂災害":
		return model.DisasterTypeLandslide
	case "台風":
		return model.DisasterTypeTyphoon
	default:
		return model.DisasterTypeOther
	}
}
