package model

import (
	"testing"
)

func TestCalculateOverallRisk_Empty(t *testing.T) {
	m := &MeshRiskData{}
	result := m.CalculateOverallRisk()
	if result != RiskLevelUnknown {
		t.Errorf("expected RiskLevelUnknown, got %s", result)
	}
}

func TestCalculateOverallRisk_SingleRisk(t *testing.T) {
	m := &MeshRiskData{
		Earthquake: &EarthquakeRiskInfo{Level: RiskLevelHigh},
	}
	result := m.CalculateOverallRisk()
	if result != RiskLevelHigh {
		t.Errorf("expected RiskLevelHigh, got %s", result)
	}
}

func TestCalculateOverallRisk_MultipleRisks(t *testing.T) {
	tests := []struct {
		name     string
		data     *MeshRiskData
		expected RiskLevel
	}{
		{
			name: "highest is earthquake",
			data: &MeshRiskData{
				Earthquake: &EarthquakeRiskInfo{Level: RiskLevelHigh},
				Flood:      &FloodRisk{Level: RiskLevelLow},
			},
			expected: RiskLevelHigh,
		},
		{
			name: "highest is flood",
			data: &MeshRiskData{
				Earthquake: &EarthquakeRiskInfo{Level: RiskLevelLow},
				Flood:      &FloodRisk{Level: RiskLevelMedium},
			},
			expected: RiskLevelMedium,
		},
		{
			name: "all none",
			data: &MeshRiskData{
				Earthquake: &EarthquakeRiskInfo{Level: RiskLevelNone},
				Flood:      &FloodRisk{Level: RiskLevelNone},
			},
			expected: RiskLevelNone,
		},
		{
			name: "mixed with unknown",
			data: &MeshRiskData{
				Earthquake: &EarthquakeRiskInfo{Level: RiskLevelUnknown},
				Flood:      &FloodRisk{Level: RiskLevelLow},
			},
			expected: RiskLevelLow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.data.CalculateOverallRisk()
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestGetHighRiskTypes(t *testing.T) {
	tests := []struct {
		name         string
		data         *MeshRiskData
		expectedLen  int
		expectedType RiskType
	}{
		{
			name:        "no high risks",
			data:        &MeshRiskData{},
			expectedLen: 0,
		},
		{
			name: "low risk only",
			data: &MeshRiskData{
				Earthquake: &EarthquakeRiskInfo{Level: RiskLevelLow},
			},
			expectedLen: 0,
		},
		{
			name: "one high risk",
			data: &MeshRiskData{
				Earthquake: &EarthquakeRiskInfo{Level: RiskLevelHigh},
			},
			expectedLen:  1,
			expectedType: RiskTypeEarthquake,
		},
		{
			name: "medium counts as high",
			data: &MeshRiskData{
				Flood: &FloodRisk{Level: RiskLevelMedium},
			},
			expectedLen:  1,
			expectedType: RiskTypeFlood,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.data.GetHighRiskTypes()
			if len(result) != tt.expectedLen {
				t.Errorf("expected %d types, got %d", tt.expectedLen, len(result))
			}
			if tt.expectedLen > 0 && result[0] != tt.expectedType {
				t.Errorf("expected %s, got %s", tt.expectedType, result[0])
			}
		})
	}
}

func TestIsHighOrMedium(t *testing.T) {
	tests := []struct {
		level    RiskLevel
		expected bool
	}{
		{RiskLevelHigh, true},
		{RiskLevelMedium, true},
		{RiskLevelLow, false},
		{RiskLevelNone, false},
		{RiskLevelUnknown, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.level), func(t *testing.T) {
			result := tt.level.IsHighOrMedium()
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestCompareRiskLevel(t *testing.T) {
	tests := []struct {
		name     string
		a, b     RiskLevel
		positive bool
		zero     bool
	}{
		{"high > low", RiskLevelHigh, RiskLevelLow, true, false},
		{"low < high", RiskLevelLow, RiskLevelHigh, false, false},
		{"same level", RiskLevelMedium, RiskLevelMedium, false, true},
		{"none > unknown", RiskLevelNone, RiskLevelUnknown, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := compareRiskLevel(tt.a, tt.b)
			if tt.zero && result != 0 {
				t.Errorf("expected 0, got %d", result)
			}
			if tt.positive && result <= 0 {
				t.Errorf("expected positive, got %d", result)
			}
			if !tt.positive && !tt.zero && result >= 0 {
				t.Errorf("expected negative, got %d", result)
			}
		})
	}
}

func TestCalculateEarthquakeRiskLevel(t *testing.T) {
	tests := []struct {
		name     string
		prob     float64
		expected RiskLevel
	}{
		{"negative value", -1, RiskLevelNone},
		{"zero", 0, RiskLevelNone},
		{"just above zero", 0.1, RiskLevelLow},
		{"at medium threshold", EarthquakeThresholdMedium, RiskLevelLow},
		{"just above medium threshold", EarthquakeThresholdMedium + 0.1, RiskLevelMedium},
		{"at high threshold", EarthquakeThresholdHigh, RiskLevelMedium},
		{"just above high threshold", EarthquakeThresholdHigh + 0.1, RiskLevelHigh},
		{"very high value", 100, RiskLevelHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateEarthquakeRiskLevel(tt.prob)
			if result != tt.expected {
				t.Errorf("prob=%v: expected %s, got %s", tt.prob, tt.expected, result)
			}
		})
	}
}

func TestCalculateLiquefactionRiskLevel(t *testing.T) {
	tests := []struct {
		name     string
		plValue  float64
		expected RiskLevel
	}{
		{"negative value", -1, RiskLevelNone},
		{"zero", 0, RiskLevelNone},
		{"just above zero", 0.1, RiskLevelLow},
		{"at medium threshold", LiquefactionThresholdMedium, RiskLevelLow},
		{"just above medium threshold", LiquefactionThresholdMedium + 0.1, RiskLevelMedium},
		{"at high threshold", LiquefactionThresholdHigh, RiskLevelMedium},
		{"just above high threshold", LiquefactionThresholdHigh + 0.1, RiskLevelHigh},
		{"very high value", 30, RiskLevelHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateLiquefactionRiskLevel(tt.plValue)
			if result != tt.expected {
				t.Errorf("plValue=%v: expected %s, got %s", tt.plValue, tt.expected, result)
			}
		})
	}
}

func TestCalculateFloodRiskLevel(t *testing.T) {
	tests := []struct {
		name     string
		depth    float64
		expected RiskLevel
	}{
		{"negative value", -1, RiskLevelNone},
		{"zero", 0, RiskLevelNone},
		{"just above zero", 0.1, RiskLevelLow},
		{"at medium threshold", FloodThresholdMedium, RiskLevelLow},
		{"just above medium threshold", FloodThresholdMedium + 0.1, RiskLevelMedium},
		{"at high threshold", FloodThresholdHigh, RiskLevelMedium},
		{"just above high threshold", FloodThresholdHigh + 0.1, RiskLevelHigh},
		{"very high value", 10, RiskLevelHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateFloodRiskLevel(tt.depth)
			if result != tt.expected {
				t.Errorf("depth=%v: expected %s, got %s", tt.depth, tt.expected, result)
			}
		})
	}
}

func TestCalculateLandslideRiskLevel(t *testing.T) {
	tests := []struct {
		name      string
		inSpecial bool
		inWarning bool
		expected  RiskLevel
	}{
		{"no area", false, false, RiskLevelNone},
		{"warning area only", false, true, RiskLevelMedium},
		{"special area only", true, false, RiskLevelHigh},
		{"both areas (special takes precedence)", true, true, RiskLevelHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateLandslideRiskLevel(tt.inSpecial, tt.inWarning)
			if result != tt.expected {
				t.Errorf("special=%v,warning=%v: expected %s, got %s",
					tt.inSpecial, tt.inWarning, tt.expected, result)
			}
		})
	}
}

func TestCalculateTsunamiRiskLevel(t *testing.T) {
	tests := []struct {
		name     string
		depth    float64
		expected RiskLevel
	}{
		{"negative value", -1, RiskLevelNone},
		{"zero", 0, RiskLevelNone},
		{"just above zero", 0.1, RiskLevelLow},
		{"at medium threshold", TsunamiThresholdMedium, RiskLevelLow},
		{"just above medium threshold", TsunamiThresholdMedium + 0.1, RiskLevelMedium},
		{"at high threshold", TsunamiThresholdHigh, RiskLevelMedium},
		{"just above high threshold", TsunamiThresholdHigh + 0.1, RiskLevelHigh},
		{"very high value", 10, RiskLevelHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CalculateTsunamiRiskLevel(tt.depth)
			if result != tt.expected {
				t.Errorf("depth=%v: expected %s, got %s", tt.depth, tt.expected, result)
			}
		})
	}
}

func TestThresholdConstants(t *testing.T) {
	if EarthquakeThresholdHigh <= EarthquakeThresholdMedium {
		t.Errorf("EarthquakeThresholdHigh (%v) should be greater than EarthquakeThresholdMedium (%v)",
			EarthquakeThresholdHigh, EarthquakeThresholdMedium)
	}

	if LiquefactionThresholdHigh <= LiquefactionThresholdMedium {
		t.Errorf("LiquefactionThresholdHigh (%v) should be greater than LiquefactionThresholdMedium (%v)",
			LiquefactionThresholdHigh, LiquefactionThresholdMedium)
	}

	if FloodThresholdHigh <= FloodThresholdMedium {
		t.Errorf("FloodThresholdHigh (%v) should be greater than FloodThresholdMedium (%v)",
			FloodThresholdHigh, FloodThresholdMedium)
	}

	if TsunamiThresholdHigh <= TsunamiThresholdMedium {
		t.Errorf("TsunamiThresholdHigh (%v) should be greater than TsunamiThresholdMedium (%v)",
			TsunamiThresholdHigh, TsunamiThresholdMedium)
	}
}
