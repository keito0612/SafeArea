package batch

import (
	"testing"

	"app/internal/domain/model"
)

func TestTileAnalyzer_AnalyzeFloodTile_NilData(t *testing.T) {
	analyzer := NewTileAnalyzer()

	result, err := analyzer.AnalyzeFloodTile(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != nil {
		t.Error("expected nil result for nil data")
	}
}

func TestTileAnalyzer_AnalyzeFloodTile_EmptyData(t *testing.T) {
	analyzer := NewTileAnalyzer()

	result, err := analyzer.AnalyzeFloodTile([]byte{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != nil {
		t.Error("expected nil result for empty data")
	}
}

func TestTileAnalyzer_AnalyzeTsunamiTile_NilData(t *testing.T) {
	analyzer := NewTileAnalyzer()

	result, err := analyzer.AnalyzeTsunamiTile(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != nil {
		t.Error("expected nil result for nil data")
	}
}

func TestTileAnalyzer_AnalyzeLandslideTile_NilData(t *testing.T) {
	analyzer := NewTileAnalyzer()

	result, err := analyzer.AnalyzeLandslideTile(nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result != nil {
		t.Error("expected nil result for nil data")
	}
}

func TestMeshToTiles(t *testing.T) {
	meshCode := "53394611"
	zoom := 14

	tiles := MeshToTiles(meshCode, zoom)

	if len(tiles) == 0 {
		t.Error("expected at least one tile")
	}

	for _, tile := range tiles {
		if tile.Z != zoom {
			t.Errorf("expected zoom %d, got %d", zoom, tile.Z)
		}
	}
}

func TestMeshCodeToBounds(t *testing.T) {
	tests := []struct {
		name     string
		meshCode string
		hasData  bool
	}{
		{
			name:     "valid 8-digit mesh code",
			meshCode: "53394611",
			hasData:  true,
		},
		{
			name:     "valid 6-digit mesh code",
			meshCode: "533946",
			hasData:  true,
		},
		{
			name:     "valid 4-digit mesh code",
			meshCode: "5339",
			hasData:  true,
		},
		{
			name:     "too short mesh code",
			meshCode: "533",
			hasData:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			minLat, maxLat, minLng, maxLng := meshCodeToBounds(tt.meshCode)

			if tt.hasData {
				if minLat == 0 && maxLat == 0 && minLng == 0 && maxLng == 0 {
					t.Error("expected non-zero bounds")
				}
				if minLat >= maxLat {
					t.Errorf("minLat (%f) should be less than maxLat (%f)", minLat, maxLat)
				}
				if minLng >= maxLng {
					t.Errorf("minLng (%f) should be less than maxLng (%f)", minLng, maxLng)
				}
			} else {
				if minLat != 0 || maxLat != 0 || minLng != 0 || maxLng != 0 {
					t.Error("expected zero bounds for invalid mesh code")
				}
			}
		})
	}
}

func TestGenerateFloodDescription(t *testing.T) {
	tests := []struct {
		name     string
		depth    float64
		level    model.RiskLevel
		contains string
	}{
		{
			name:     "high risk",
			depth:    5.0,
			level:    model.RiskLevelHigh,
			contains: "5.0m以上",
		},
		{
			name:     "medium risk",
			depth:    1.5,
			level:    model.RiskLevelMedium,
			contains: "1.5m",
		},
		{
			name:     "low risk",
			depth:    0.3,
			level:    model.RiskLevelLow,
			contains: "0.3m未満",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			desc := generateFloodDescription(tt.depth, tt.level)
			if desc == "" {
				t.Error("expected non-empty description")
			}
		})
	}
}

func TestGenerateTsunamiDescription(t *testing.T) {
	tests := []struct {
		name  string
		depth float64
		level model.RiskLevel
	}{
		{
			name:  "high risk",
			depth: 5.0,
			level: model.RiskLevelHigh,
		},
		{
			name:  "medium risk",
			depth: 1.5,
			level: model.RiskLevelMedium,
		},
		{
			name:  "low risk",
			depth: 0.3,
			level: model.RiskLevelLow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			desc := generateTsunamiDescription(tt.depth, tt.level)
			if desc == "" {
				t.Error("expected non-empty description")
			}
		})
	}
}

func TestGenerateLandslideDescription(t *testing.T) {
	tests := []struct {
		name          string
		inSpecialArea bool
		inWarningArea bool
		level         model.RiskLevel
		contains      string
	}{
		{
			name:          "special area",
			inSpecialArea: true,
			inWarningArea: true,
			level:         model.RiskLevelHigh,
			contains:      "特別警戒区域",
		},
		{
			name:          "warning area only",
			inSpecialArea: false,
			inWarningArea: true,
			level:         model.RiskLevelMedium,
			contains:      "警戒区域",
		},
		{
			name:          "no area",
			inSpecialArea: false,
			inWarningArea: false,
			level:         model.RiskLevelNone,
			contains:      "データなし",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			desc := generateLandslideDescription(tt.inSpecialArea, tt.inWarningArea, tt.level)
			if desc == "" {
				t.Error("expected non-empty description")
			}
		})
	}
}

func TestColorMatches(t *testing.T) {
	tests := []struct {
		name      string
		r, g, b   uint8
		tr, tg    uint8
		tb        uint8
		expected  bool
	}{
		{
			name:     "exact match",
			r:        255, g: 0, b: 0,
			tr: 255, tg: 0, tb: 0,
			expected: true,
		},
		{
			name:     "within threshold",
			r:        250, g: 5, b: 5,
			tr: 255, tg: 0, tb: 0,
			expected: true,
		},
		{
			name:     "outside threshold",
			r:        200, g: 50, b: 50,
			tr: 255, tg: 0, tb: 0,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := struct {
				R, G, B, A uint8
			}{tt.tr, tt.tg, tt.tb, 255}

			result := colorMatches(tt.r, tt.g, tt.b, struct {
				R, G, B, A uint8
			}(target))

			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
