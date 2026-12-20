package batch

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	"app/internal/domain/model"
	"app/internal/dto/external"
	extClient "app/internal/infrastructure/external"
	"app/internal/util"
)

const (
	defaultJSHISYear  = "Y2024"
	defaultOutputPath = "data/earthquake_risk.json"
)

// JSHISImporterConfig contains configuration for the J-SHIS importer
type JSHISImporterConfig struct {
	Year       string
	OutputPath string
	MeshCodes  []string // メッシュコードリスト（空の場合はデフォルトの主要都市）
	DryRun     bool
}

// DefaultJSHISImporterConfig returns the default configuration
func DefaultJSHISImporterConfig() JSHISImporterConfig {
	return JSHISImporterConfig{
		Year:       defaultJSHISYear,
		OutputPath: defaultOutputPath,
		DryRun:     false,
	}
}

// 主要都市の座標リスト
var defaultCityLocations = []struct {
	Name string
	Lat  float64
	Lng  float64
}{
	{"東京駅", 35.6812, 139.7671},
	{"渋谷", 35.6580, 139.7016},
	{"新宿", 35.6896, 139.6922},
	{"池袋", 35.7295, 139.7109},
	{"品川", 35.6284, 139.7387},
	{"上野", 35.7141, 139.7774},
	{"江東区豊洲", 35.6550, 139.7930},
	{"横浜駅", 35.4657, 139.6223},
	{"川崎", 35.5308, 139.7030},
	{"大宮", 35.9063, 139.6238},
	{"千葉", 35.6074, 140.1065},
	{"大阪駅", 34.7024, 135.4959},
	{"梅田", 34.7055, 135.4983},
	{"難波", 34.6659, 135.5012},
	{"名古屋駅", 35.1709, 136.8815},
	{"札幌駅", 43.0687, 141.3509},
	{"仙台駅", 38.2601, 140.8821},
	{"広島駅", 34.3983, 132.4752},
	{"福岡博多", 33.5902, 130.4207},
	{"神戸三宮", 34.6951, 135.1979},
	{"京都駅", 34.9858, 135.7588},
	{"静岡", 34.9756, 138.3827},
	{"浜松", 34.7108, 137.7261},
	{"新潟", 37.9161, 139.0364},
	{"金沢", 36.5783, 136.6478},
	{"岡山", 34.6655, 133.9185},
	{"熊本", 32.7898, 130.7417},
	{"鹿児島", 31.5966, 130.5571},
	{"那覇", 26.2124, 127.6809},
	{"世田谷区", 35.6462, 139.6532},
	{"大田区", 35.5614, 139.7160},
}

// JSHISImporter imports earthquake and liquefaction data from J-SHIS
type JSHISImporter struct {
	config JSHISImporterConfig
	client *extClient.JSHISClient
	logger *slog.Logger
}

// NewJSHISImporter creates a new J-SHIS importer
func NewJSHISImporter(config JSHISImporterConfig, client *extClient.JSHISClient, logger *slog.Logger) *JSHISImporter {
	if logger == nil {
		logger = slog.Default()
	}
	return &JSHISImporter{
		config: config,
		client: client,
		logger: logger,
	}
}

// Name returns the job name
func (i *JSHISImporter) Name() string {
	return "jshis_importer"
}

// Run executes the import job
func (i *JSHISImporter) Run(ctx context.Context) (*JobResult, error) {
	result := NewJobResult(i.Name())
	startTime := time.Now()

	riskData := make(map[string]*model.MeshRiskData)

	// メッシュコードが指定されている場合はそれを使用
	if len(i.config.MeshCodes) > 0 {
		for _, meshCode := range i.config.MeshCodes {
			select {
			case <-ctx.Done():
				result.MarkFailure("context cancelled")
				return result, ctx.Err()
			default:
			}

			i.logger.Info("Processing mesh code",
				slog.String("mesh_code", meshCode),
			)

			meshInfo, err := i.client.GetMeshInfo(ctx, i.config.Year, meshCode)
			if err != nil {
				i.logger.Error("Failed to fetch data for mesh",
					slog.String("mesh_code", meshCode),
					slog.String("error", err.Error()),
				)
				result.AddError(fmt.Sprintf("mesh %s: %v", meshCode, err))
				continue
			}

			i.processFeatures(meshInfo.Features, riskData, result)
		}
	} else {
		// デフォルトは主要都市の座標から取得
		for _, city := range defaultCityLocations {
			select {
			case <-ctx.Done():
				result.MarkFailure("context cancelled")
				return result, ctx.Err()
			default:
			}

			i.logger.Info("Processing city",
				slog.String("name", city.Name),
				slog.Float64("lat", city.Lat),
				slog.Float64("lng", city.Lng),
			)

			meshInfo, err := i.client.GetMeshInfoByPosition(ctx, i.config.Year, city.Lat, city.Lng)
			if err != nil {
				i.logger.Error("Failed to fetch data for city",
					slog.String("name", city.Name),
					slog.String("error", err.Error()),
				)
				result.AddError(fmt.Sprintf("city %s: %v", city.Name, err))
				continue
			}

			i.processFeatures(meshInfo.Features, riskData, result)

			// 周辺メッシュも取得
			meshCode := util.LatLngToMeshCode(city.Lat, city.Lng)
			neighbors, err := util.GetNeighborMeshCodes(meshCode)
			if err == nil {
				for _, neighborMesh := range neighbors {
					neighborLat, neighborLng, err := util.MeshCodeToLatLng(neighborMesh)
					if err != nil {
						continue
					}

					neighborInfo, err := i.client.GetMeshInfoByPosition(ctx, i.config.Year, neighborLat, neighborLng)
					if err != nil {
						continue
					}
					i.processFeatures(neighborInfo.Features, riskData, result)
				}
			}
		}
	}

	if !i.config.DryRun && len(riskData) > 0 {
		if err := i.saveToFile(riskData); err != nil {
			result.MarkFailure(fmt.Sprintf("failed to save data: %v", err))
			return result, err
		}
	}

	result.Duration = time.Since(startTime)
	if result.ErrorCount > 0 && result.SavedRecords == 0 {
		result.MarkFailure(fmt.Sprintf("All requests failed (%d errors)", result.ErrorCount))
	} else {
		result.MarkSuccess(fmt.Sprintf("Imported %d mesh records", result.SavedRecords))
	}

	return result, nil
}

func (i *JSHISImporter) processFeatures(features []external.JSHISFeature, riskData map[string]*model.MeshRiskData, result *JobResult) {
	for _, feature := range features {
		result.TotalRecords++
		meshCode := feature.Properties.MeshCode
		if meshCode == "" {
			continue
		}

		risk := i.convertToRiskData(feature.Properties)
		if existing, ok := riskData[meshCode]; ok {
			i.mergeRiskData(existing, risk)
		} else {
			riskData[meshCode] = risk
		}
		result.SavedRecords++
	}
}

func (i *JSHISImporter) convertToRiskData(props external.JSHISProperties) *model.MeshRiskData {
	earthquakeLevel := model.CalculateEarthquakeRiskLevel(props.SI6)
	earthquakeDesc := i.generateEarthquakeDescription(props.SI6, earthquakeLevel)

	liquefactionLevel := i.calculateLiquefactionLevel(props.AVS30)
	liquefactionPL := i.estimatePLFromAVS30(props.AVS30)
	liquefactionDesc := i.generateLiquefactionDescription(props.AVS30, liquefactionLevel)

	return &model.MeshRiskData{
		MeshCode: props.MeshCode,
		Earthquake: &model.EarthquakeRiskInfo{
			Level:         earthquakeLevel,
			SI6Prob30Year: props.SI6,
			Description:   earthquakeDesc,
		},
		Liquefaction: &model.LiquefactionRisk{
			Level:       liquefactionLevel,
			PLValue:     liquefactionPL,
			Description: liquefactionDesc,
		},
	}
}

func (i *JSHISImporter) calculateLiquefactionLevel(avs30 float64) model.RiskLevel {
	if avs30 <= 0 {
		return model.RiskLevelUnknown
	}
	if avs30 < 180 {
		return model.RiskLevelHigh
	}
	if avs30 < 300 {
		return model.RiskLevelMedium
	}
	return model.RiskLevelLow
}

func (i *JSHISImporter) estimatePLFromAVS30(avs30 float64) float64 {
	if avs30 <= 0 {
		return 0
	}
	if avs30 < 180 {
		return 20.0
	}
	if avs30 < 300 {
		return 10.0
	}
	return 2.0
}

func (i *JSHISImporter) generateEarthquakeDescription(prob float64, level model.RiskLevel) string {
	switch level {
	case model.RiskLevelHigh:
		return fmt.Sprintf("30年以内に震度6弱以上の発生確率が高い (%.1f%%)", prob)
	case model.RiskLevelMedium:
		return fmt.Sprintf("30年以内に震度6弱以上の発生確率がやや高い (%.1f%%)", prob)
	case model.RiskLevelLow:
		return fmt.Sprintf("30年以内に震度6弱以上の発生確率が低い (%.1f%%)", prob)
	default:
		return "地震リスクデータなし"
	}
}

func (i *JSHISImporter) generateLiquefactionDescription(avs30 float64, level model.RiskLevel) string {
	switch level {
	case model.RiskLevelHigh:
		return fmt.Sprintf("液状化の可能性が高い (表層地盤: %.0fm/s)", avs30)
	case model.RiskLevelMedium:
		return fmt.Sprintf("液状化の可能性がやや高い (表層地盤: %.0fm/s)", avs30)
	case model.RiskLevelLow:
		return fmt.Sprintf("液状化の可能性が低い (表層地盤: %.0fm/s)", avs30)
	default:
		return "液状化リスクデータなし"
	}
}

func (i *JSHISImporter) mergeRiskData(existing, new *model.MeshRiskData) {
	if new.Earthquake != nil {
		existing.Earthquake = new.Earthquake
	}
	if new.Liquefaction != nil {
		existing.Liquefaction = new.Liquefaction
	}
}

func (i *JSHISImporter) saveToFile(data map[string]*model.MeshRiskData) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(i.config.OutputPath, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	i.logger.Info("Saved risk data",
		slog.String("path", i.config.OutputPath),
		slog.Int("records", len(data)),
	)

	return nil
}
