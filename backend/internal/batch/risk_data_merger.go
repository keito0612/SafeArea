package batch

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"time"

	"app/internal/domain/model"
)

const (
	defaultMergedOutputPath = "data/risk_data.json"
)

// RiskDataMergerConfig contains configuration for the risk data merger
type RiskDataMergerConfig struct {
	EarthquakeDataPath string
	HazardmapDataPath  string
	OutputPath         string
	DryRun             bool
}

// DefaultRiskDataMergerConfig returns the default configuration
func DefaultRiskDataMergerConfig() RiskDataMergerConfig {
	return RiskDataMergerConfig{
		EarthquakeDataPath: "data/earthquake_risk.json",
		HazardmapDataPath:  "data/hazardmap_risk.json",
		OutputPath:         defaultMergedOutputPath,
		DryRun:             false,
	}
}

// RiskDataMerger merges risk data from multiple sources
type RiskDataMerger struct {
	config RiskDataMergerConfig
	logger *slog.Logger
}

// NewRiskDataMerger creates a new risk data merger
func NewRiskDataMerger(config RiskDataMergerConfig, logger *slog.Logger) *RiskDataMerger {
	if logger == nil {
		logger = slog.Default()
	}
	return &RiskDataMerger{
		config: config,
		logger: logger,
	}
}

// Name returns the job name
func (m *RiskDataMerger) Name() string {
	return "risk_data_merger"
}

// Run executes the merge job
func (m *RiskDataMerger) Run(ctx context.Context) (*JobResult, error) {
	result := NewJobResult(m.Name())
	startTime := time.Now()

	mergedData := make(map[string]*model.MeshRiskData)

	earthquakeData, err := m.loadRiskData(m.config.EarthquakeDataPath)
	if err != nil {
		m.logger.Warn("Failed to load earthquake data",
			slog.String("path", m.config.EarthquakeDataPath),
			slog.String("error", err.Error()),
		)
	} else {
		result.TotalRecords += len(earthquakeData)
		for meshCode, data := range earthquakeData {
			if existing, ok := mergedData[meshCode]; ok {
				m.mergeInto(existing, data)
			} else {
				mergedData[meshCode] = data
			}
		}
		m.logger.Info("Loaded earthquake data",
			slog.String("path", m.config.EarthquakeDataPath),
			slog.Int("records", len(earthquakeData)),
		)
	}

	hazardmapData, err := m.loadRiskData(m.config.HazardmapDataPath)
	if err != nil {
		m.logger.Warn("Failed to load hazardmap data",
			slog.String("path", m.config.HazardmapDataPath),
			slog.String("error", err.Error()),
		)
	} else {
		result.TotalRecords += len(hazardmapData)
		for meshCode, data := range hazardmapData {
			if existing, ok := mergedData[meshCode]; ok {
				m.mergeInto(existing, data)
			} else {
				mergedData[meshCode] = data
			}
		}
		m.logger.Info("Loaded hazardmap data",
			slog.String("path", m.config.HazardmapDataPath),
			slog.Int("records", len(hazardmapData)),
		)
	}

	if len(mergedData) == 0 {
		result.MarkFailure("no data to merge")
		return result, nil
	}

	result.SavedRecords = len(mergedData)

	if !m.config.DryRun {
		if err := m.saveToFile(mergedData); err != nil {
			result.MarkFailure(fmt.Sprintf("failed to save data: %v", err))
			return result, err
		}
	}

	result.Duration = time.Since(startTime)
	result.MarkSuccess(fmt.Sprintf("Merged %d mesh records", result.SavedRecords))

	return result, nil
}

func (m *RiskDataMerger) loadRiskData(path string) (map[string]*model.MeshRiskData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var riskData map[string]*model.MeshRiskData
	if err := json.Unmarshal(data, &riskData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return riskData, nil
}

func (m *RiskDataMerger) mergeInto(existing, new *model.MeshRiskData) {
	if new.Earthquake != nil {
		existing.Earthquake = new.Earthquake
	}
	if new.Liquefaction != nil {
		existing.Liquefaction = new.Liquefaction
	}
	if new.Flood != nil {
		existing.Flood = new.Flood
	}
	if new.Tsunami != nil {
		existing.Tsunami = new.Tsunami
	}
	if new.Landslide != nil {
		existing.Landslide = new.Landslide
	}
}

func (m *RiskDataMerger) saveToFile(data map[string]*model.MeshRiskData) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(m.config.OutputPath, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	m.logger.Info("Saved merged risk data",
		slog.String("path", m.config.OutputPath),
		slog.Int("records", len(data)),
	)

	return nil
}

// MergeRiskDataFiles is a utility function to merge multiple risk data files
func MergeRiskDataFiles(inputPaths []string, outputPath string) error {
	mergedData := make(map[string]*model.MeshRiskData)

	for _, path := range inputPaths {
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", path, err)
		}

		var riskData map[string]*model.MeshRiskData
		if err := json.Unmarshal(data, &riskData); err != nil {
			return fmt.Errorf("failed to unmarshal %s: %w", path, err)
		}

		for meshCode, risk := range riskData {
			if existing, ok := mergedData[meshCode]; ok {
				if risk.Earthquake != nil {
					existing.Earthquake = risk.Earthquake
				}
				if risk.Liquefaction != nil {
					existing.Liquefaction = risk.Liquefaction
				}
				if risk.Flood != nil {
					existing.Flood = risk.Flood
				}
				if risk.Tsunami != nil {
					existing.Tsunami = risk.Tsunami
				}
				if risk.Landslide != nil {
					existing.Landslide = risk.Landslide
				}
			} else {
				mergedData[meshCode] = risk
			}
		}
	}

	jsonData, err := json.MarshalIndent(mergedData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(outputPath, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
