package model

type RiskType string

const (
	RiskTypeEarthquake   RiskType = "earthquake"
	RiskTypeLiquefaction RiskType = "liquefaction"
	RiskTypeFlood        RiskType = "flood"
	RiskTypeLandslide    RiskType = "landslide"
	RiskTypeTsunami      RiskType = "tsunami"
)

type RiskLevel string

const (
	RiskLevelHigh    RiskLevel = "high"
	RiskLevelMedium  RiskLevel = "medium"
	RiskLevelLow     RiskLevel = "low"
	RiskLevelNone    RiskLevel = "none"
	RiskLevelUnknown RiskLevel = "unknown"
)

const riskTypeCount = 5

var riskLevelOrder = map[RiskLevel]int{
	RiskLevelHigh:    4,
	RiskLevelMedium:  3,
	RiskLevelLow:     2,
	RiskLevelNone:    1,
	RiskLevelUnknown: 0,
}

const (
	EarthquakeThresholdHigh   = 26.0
	EarthquakeThresholdMedium = 6.0

	LiquefactionThresholdHigh   = 15.0
	LiquefactionThresholdMedium = 5.0

	FloodThresholdHigh   = 3.0
	FloodThresholdMedium = 0.5

	TsunamiThresholdHigh   = 2.0
	TsunamiThresholdMedium = 0.3
)

type MeshRiskData struct {
	MeshCode     string              `json:"mesh_code"`
	Earthquake   *EarthquakeRiskInfo `json:"earthquake,omitempty"`
	Liquefaction *LiquefactionRisk   `json:"liquefaction,omitempty"`
	Flood        *FloodRisk          `json:"flood,omitempty"`
	Landslide    *LandslideRisk      `json:"landslide,omitempty"`
	Tsunami      *TsunamiRisk        `json:"tsunami,omitempty"`
}

type EarthquakeRiskInfo struct {
	Level         RiskLevel `json:"level"`
	SI6Prob30Year float64   `json:"si6_prob_30year"`
	Description   string    `json:"description"`
}

type LiquefactionRisk struct {
	Level       RiskLevel `json:"level"`
	PLValue     float64   `json:"pl_value"`
	Description string    `json:"description"`
}

type FloodRisk struct {
	Level       RiskLevel `json:"level"`
	DepthMax    float64   `json:"depth_max"`
	Description string    `json:"description"`
}

type LandslideRisk struct {
	Level         RiskLevel `json:"level"`
	InWarningArea bool      `json:"in_warning_area"`
	InSpecialArea bool      `json:"in_special_area"`
	Description   string    `json:"description"`
}

type TsunamiRisk struct {
	Level       RiskLevel `json:"level"`
	DepthMax    float64   `json:"depth_max"`
	Description string    `json:"description"`
}

func (level RiskLevel) IsHighOrMedium() bool {
	return level == RiskLevelHigh || level == RiskLevelMedium
}

func compareRiskLevel(a, b RiskLevel) int {
	return riskLevelOrder[a] - riskLevelOrder[b]
}

func (m *MeshRiskData) collectRiskLevels() []RiskLevel {
	levels := make([]RiskLevel, 0, riskTypeCount)

	if m.Earthquake != nil {
		levels = append(levels, m.Earthquake.Level)
	}
	if m.Liquefaction != nil {
		levels = append(levels, m.Liquefaction.Level)
	}
	if m.Flood != nil {
		levels = append(levels, m.Flood.Level)
	}
	if m.Landslide != nil {
		levels = append(levels, m.Landslide.Level)
	}
	if m.Tsunami != nil {
		levels = append(levels, m.Tsunami.Level)
	}

	return levels
}

func (m *MeshRiskData) CalculateOverallRisk() RiskLevel {
	levels := m.collectRiskLevels()

	if len(levels) == 0 {
		return RiskLevelUnknown
	}

	maxLevel := levels[0]
	for _, level := range levels[1:] {
		if compareRiskLevel(level, maxLevel) > 0 {
			maxLevel = level
		}
	}

	return maxLevel
}

func (m *MeshRiskData) GetHighRiskTypes() []RiskType {
	types := make([]RiskType, 0, riskTypeCount)

	if m.Earthquake != nil && m.Earthquake.Level.IsHighOrMedium() {
		types = append(types, RiskTypeEarthquake)
	}
	if m.Liquefaction != nil && m.Liquefaction.Level.IsHighOrMedium() {
		types = append(types, RiskTypeLiquefaction)
	}
	if m.Flood != nil && m.Flood.Level.IsHighOrMedium() {
		types = append(types, RiskTypeFlood)
	}
	if m.Landslide != nil && m.Landslide.Level.IsHighOrMedium() {
		types = append(types, RiskTypeLandslide)
	}
	if m.Tsunami != nil && m.Tsunami.Level.IsHighOrMedium() {
		types = append(types, RiskTypeTsunami)
	}

	return types
}

func CalculateEarthquakeRiskLevel(prob float64) RiskLevel {
	if prob <= 0 {
		return RiskLevelNone
	}
	if prob > EarthquakeThresholdHigh {
		return RiskLevelHigh
	}
	if prob > EarthquakeThresholdMedium {
		return RiskLevelMedium
	}
	return RiskLevelLow
}

func CalculateLiquefactionRiskLevel(plValue float64) RiskLevel {
	if plValue <= 0 {
		return RiskLevelNone
	}
	if plValue > LiquefactionThresholdHigh {
		return RiskLevelHigh
	}
	if plValue > LiquefactionThresholdMedium {
		return RiskLevelMedium
	}
	return RiskLevelLow
}

func CalculateFloodRiskLevel(depthMax float64) RiskLevel {
	if depthMax <= 0 {
		return RiskLevelNone
	}
	if depthMax > FloodThresholdHigh {
		return RiskLevelHigh
	}
	if depthMax > FloodThresholdMedium {
		return RiskLevelMedium
	}
	return RiskLevelLow
}

func CalculateLandslideRiskLevel(inSpecialArea, inWarningArea bool) RiskLevel {
	if inSpecialArea {
		return RiskLevelHigh
	}
	if inWarningArea {
		return RiskLevelMedium
	}
	return RiskLevelNone
}

func CalculateTsunamiRiskLevel(depthMax float64) RiskLevel {
	if depthMax <= 0 {
		return RiskLevelNone
	}
	if depthMax > TsunamiThresholdHigh {
		return RiskLevelHigh
	}
	if depthMax > TsunamiThresholdMedium {
		return RiskLevelMedium
	}
	return RiskLevelLow
}
