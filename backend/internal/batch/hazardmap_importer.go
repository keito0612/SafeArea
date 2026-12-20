package batch

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	"app/internal/domain/model"
	"app/internal/infrastructure/external"
	"app/internal/util"
)

const (
	defaultHazardmapOutputPath = "data/hazardmap_risk.json"
	defaultTileZoom            = 14
)

// 主要都市の座標リスト（ハザードマップ取得用）
var defaultHazardmapLocations = []struct {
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

// HazardmapImporterConfig contains configuration for the hazardmap importer
type HazardmapImporterConfig struct {
	OutputPath  string
	TileZoom    int
	MeshCodes   []string // Target mesh codes
	DryRun      bool
}

// DefaultHazardmapImporterConfig returns the default configuration
func DefaultHazardmapImporterConfig() HazardmapImporterConfig {
	return HazardmapImporterConfig{
		OutputPath: defaultHazardmapOutputPath,
		TileZoom:   defaultTileZoom,
		DryRun:     false,
	}
}

// HazardmapImporter imports flood, tsunami, and landslide data from hazard map tiles
type HazardmapImporter struct {
	config   HazardmapImporterConfig
	client   *external.HazardmapClient
	analyzer *TileAnalyzer
	logger   *slog.Logger
}

// NewHazardmapImporter creates a new hazardmap importer
func NewHazardmapImporter(
	config HazardmapImporterConfig,
	client *external.HazardmapClient,
	logger *slog.Logger,
) *HazardmapImporter {
	if logger == nil {
		logger = slog.Default()
	}
	return &HazardmapImporter{
		config:   config,
		client:   client,
		analyzer: NewTileAnalyzer(),
		logger:   logger,
	}
}

// Name returns the job name
func (i *HazardmapImporter) Name() string {
	return "hazardmap_importer"
}

// Run executes the import job
func (i *HazardmapImporter) Run(ctx context.Context) (*JobResult, error) {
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

			result.TotalRecords++

			i.logger.Info("Processing mesh",
				slog.String("mesh_code", meshCode),
			)

			risk, err := i.processMesh(ctx, meshCode)
			if err != nil {
				i.logger.Error("Failed to process mesh",
					slog.String("mesh_code", meshCode),
					slog.String("error", err.Error()),
				)
				result.AddError(fmt.Sprintf("mesh %s: %v", meshCode, err))
				continue
			}

			if risk != nil && (risk.Flood != nil || risk.Tsunami != nil || risk.Landslide != nil) {
				riskData[meshCode] = risk
				result.SavedRecords++
			}
		}
	} else {
		// デフォルトは主要都市の座標からメッシュコードを生成
		for _, city := range defaultHazardmapLocations {
			select {
			case <-ctx.Done():
				result.MarkFailure("context cancelled")
				return result, ctx.Err()
			default:
			}

			meshCode := util.LatLngToMeshCode(city.Lat, city.Lng)
			if meshCode == "" {
				continue
			}

			i.logger.Info("Processing city",
				slog.String("name", city.Name),
				slog.String("mesh_code", meshCode),
			)

			result.TotalRecords++

			risk, err := i.processMesh(ctx, meshCode)
			if err != nil {
				i.logger.Error("Failed to process city mesh",
					slog.String("name", city.Name),
					slog.String("mesh_code", meshCode),
					slog.String("error", err.Error()),
				)
				result.AddError(fmt.Sprintf("city %s (mesh %s): %v", city.Name, meshCode, err))
				continue
			}

			if risk != nil && (risk.Flood != nil || risk.Tsunami != nil || risk.Landslide != nil) {
				riskData[meshCode] = risk
				result.SavedRecords++
			}

			// 周辺メッシュも取得
			neighbors, err := util.GetNeighborMeshCodes(meshCode)
			if err == nil {
				for _, neighborMesh := range neighbors {
					neighborRisk, err := i.processMesh(ctx, neighborMesh)
					if err != nil {
						continue
					}
					if neighborRisk != nil && (neighborRisk.Flood != nil || neighborRisk.Tsunami != nil || neighborRisk.Landslide != nil) {
						riskData[neighborMesh] = neighborRisk
					}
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
	result.MarkSuccess(fmt.Sprintf("Imported %d mesh records", result.SavedRecords))

	return result, nil
}

func (i *HazardmapImporter) processMesh(ctx context.Context, meshCode string) (*model.MeshRiskData, error) {
	tiles := MeshToTiles(meshCode, i.config.TileZoom)
	if len(tiles) == 0 {
		return nil, nil
	}

	var maxFlood *model.FloodRisk
	var maxTsunami *model.TsunamiRisk
	var maxLandslide *model.LandslideRisk

	for _, tile := range tiles {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		floodTile, err := i.client.GetTile(ctx, external.HazardmapTypeFlood, tile)
		if err != nil {
			i.logger.Warn("Failed to fetch flood tile",
				slog.Any("tile", tile),
				slog.String("error", err.Error()),
			)
		}

		tsunamiTile, err := i.client.GetTile(ctx, external.HazardmapTypeTsunami, tile)
		if err != nil {
			i.logger.Warn("Failed to fetch tsunami tile",
				slog.Any("tile", tile),
				slog.String("error", err.Error()),
			)
		}

		landslideTile, err := i.client.GetTile(ctx, external.HazardmapTypeLandslide, tile)
		if err != nil {
			i.logger.Warn("Failed to fetch landslide tile",
				slog.Any("tile", tile),
				slog.String("error", err.Error()),
			)
		}

		flood, tsunami, landslide, err := i.analyzer.AnalyzeAllHazards(floodTile, tsunamiTile, landslideTile)
		if err != nil {
			i.logger.Warn("Failed to analyze tile",
				slog.Any("tile", tile),
				slog.String("error", err.Error()),
			)
			continue
		}

		maxFlood = i.mergeFloodRisk(maxFlood, flood)
		maxTsunami = i.mergeTsunamiRisk(maxTsunami, tsunami)
		maxLandslide = i.mergeLandslideRisk(maxLandslide, landslide)
	}

	if maxFlood == nil && maxTsunami == nil && maxLandslide == nil {
		return nil, nil
	}

	return &model.MeshRiskData{
		MeshCode:  meshCode,
		Flood:     maxFlood,
		Tsunami:   maxTsunami,
		Landslide: maxLandslide,
	}, nil
}

func (i *HazardmapImporter) mergeFloodRisk(existing, new *model.FloodRisk) *model.FloodRisk {
	if new == nil {
		return existing
	}
	if existing == nil {
		return new
	}
	if new.DepthMax > existing.DepthMax {
		return new
	}
	return existing
}

func (i *HazardmapImporter) mergeTsunamiRisk(existing, new *model.TsunamiRisk) *model.TsunamiRisk {
	if new == nil {
		return existing
	}
	if existing == nil {
		return new
	}
	if new.DepthMax > existing.DepthMax {
		return new
	}
	return existing
}

func (i *HazardmapImporter) mergeLandslideRisk(existing, new *model.LandslideRisk) *model.LandslideRisk {
	if new == nil {
		return existing
	}
	if existing == nil {
		return new
	}
	if new.InSpecialArea || (!existing.InSpecialArea && new.InWarningArea) {
		return new
	}
	return existing
}

func (i *HazardmapImporter) saveToFile(data map[string]*model.MeshRiskData) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(i.config.OutputPath, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	i.logger.Info("Saved hazard map risk data",
		slog.String("path", i.config.OutputPath),
		slog.Int("records", len(data)),
	)

	return nil
}
