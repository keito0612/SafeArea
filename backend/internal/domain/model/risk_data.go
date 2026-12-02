package model

// RiskType はリスク種別を表す
type RiskType string

const (
	RiskTypeEarthquake   RiskType = "earthquake"   // 地震
	RiskTypeLiquefaction RiskType = "liquefaction" // 液状化
	RiskTypeFlood        RiskType = "flood"        // 洪水
	RiskTypeLandslide    RiskType = "landslide"    // 土砂災害
	RiskTypeTsunami      RiskType = "tsunami"      // 津波
)

// MeshRiskData はメッシュ単位のリスクデータ
type MeshRiskData struct {
	MeshCode     string              `json:"mesh_code"`
	Earthquake   *EarthquakeRiskInfo `json:"earthquake,omitempty"`
	Liquefaction *LiquefactionRisk   `json:"liquefaction,omitempty"`
	Flood        *FloodRisk          `json:"flood,omitempty"`
	Landslide    *LandslideRisk      `json:"landslide,omitempty"`
	Tsunami      *TsunamiRisk        `json:"tsunami,omitempty"`
}

// EarthquakeRiskInfo は地震リスク情報（JSON用）
type EarthquakeRiskInfo struct {
	Level         RiskLevel `json:"level"`
	SI6Prob30Year float64   `json:"si6_prob_30year"` // 30年以内に震度6弱以上の確率（%）
	Description   string    `json:"description"`
}

// LiquefactionRisk は液状化リスク情報
type LiquefactionRisk struct {
	Level       RiskLevel `json:"level"`
	PLValue     float64   `json:"pl_value"` // PL値（液状化危険度指標）
	Description string    `json:"description"`
}

// FloodRisk は洪水リスク情報
type FloodRisk struct {
	Level       RiskLevel `json:"level"`
	DepthMax    float64   `json:"depth_max"` // 最大浸水深（m）
	Description string    `json:"description"`
}

// LandslideRisk は土砂災害リスク情報
type LandslideRisk struct {
	Level         RiskLevel `json:"level"`
	InWarningArea bool      `json:"in_warning_area"` // 警戒区域内か
	InSpecialArea bool      `json:"in_special_area"` // 特別警戒区域内か
	Description   string    `json:"description"`
}

// TsunamiRisk は津波リスク情報
type TsunamiRisk struct {
	Level       RiskLevel `json:"level"`
	DepthMax    float64   `json:"depth_max"` // 最大浸水深（m）
	Description string    `json:"description"`
}

// CalculateOverallRisk は全体のリスクレベルを計算する
// 最も高いリスクレベルを返す
func (m *MeshRiskData) CalculateOverallRisk() RiskLevel {
	levels := []RiskLevel{}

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

	if len(levels) == 0 {
		return RiskLevelUnknown
	}

	// 最も高いリスクレベルを返す
	maxLevel := RiskLevelNone
	for _, level := range levels {
		if compareRiskLevel(level, maxLevel) > 0 {
			maxLevel = level
		}
	}

	return maxLevel
}

// GetHighRiskTypes は高リスク（high or medium）のリスク種別を返す
func (m *MeshRiskData) GetHighRiskTypes() []RiskType {
	types := []RiskType{}

	if m.Earthquake != nil && isHighOrMedium(m.Earthquake.Level) {
		types = append(types, RiskTypeEarthquake)
	}
	if m.Liquefaction != nil && isHighOrMedium(m.Liquefaction.Level) {
		types = append(types, RiskTypeLiquefaction)
	}
	if m.Flood != nil && isHighOrMedium(m.Flood.Level) {
		types = append(types, RiskTypeFlood)
	}
	if m.Landslide != nil && isHighOrMedium(m.Landslide.Level) {
		types = append(types, RiskTypeLandslide)
	}
	if m.Tsunami != nil && isHighOrMedium(m.Tsunami.Level) {
		types = append(types, RiskTypeTsunami)
	}

	return types
}

// compareRiskLevel は2つのリスクレベルを比較する
// a > b なら正、a < b なら負、a == b なら0を返す
func compareRiskLevel(a, b RiskLevel) int {
	order := map[RiskLevel]int{
		RiskLevelHigh:    4,
		RiskLevelMedium:  3,
		RiskLevelLow:     2,
		RiskLevelNone:    1,
		RiskLevelUnknown: 0,
	}

	return order[a] - order[b]
}

// isHighOrMedium はリスクレベルがhighまたはmediumかどうかを返す
func isHighOrMedium(level RiskLevel) bool {
	return level == RiskLevelHigh || level == RiskLevelMedium
}

// CalculateEarthquakeRiskLevel は地震確率からリスクレベルを判定する
// 閾値: high > 26%, medium > 6%, low <= 6%
func CalculateEarthquakeRiskLevel(prob float64) RiskLevel {
	if prob > 26 {
		return RiskLevelHigh
	} else if prob > 6 {
		return RiskLevelMedium
	}
	return RiskLevelLow
}

// CalculateLiquefactionRiskLevel はPL値からリスクレベルを判定する
// 閾値: high > 15, medium > 5, low <= 5
func CalculateLiquefactionRiskLevel(plValue float64) RiskLevel {
	if plValue > 15 {
		return RiskLevelHigh
	} else if plValue > 5 {
		return RiskLevelMedium
	}
	return RiskLevelLow
}

// CalculateFloodRiskLevel は浸水深からリスクレベルを判定する
// 閾値: high > 3m, medium > 0.5m, low <= 0.5m
func CalculateFloodRiskLevel(depthMax float64) RiskLevel {
	if depthMax > 3.0 {
		return RiskLevelHigh
	} else if depthMax > 0.5 {
		return RiskLevelMedium
	} else if depthMax > 0 {
		return RiskLevelLow
	}
	return RiskLevelNone
}

// CalculateLandslideRiskLevel は土砂災害警戒区域情報からリスクレベルを判定する
func CalculateLandslideRiskLevel(inSpecialArea, inWarningArea bool) RiskLevel {
	if inSpecialArea {
		return RiskLevelHigh
	} else if inWarningArea {
		return RiskLevelMedium
	}
	return RiskLevelLow
}

// CalculateTsunamiRiskLevel は津波浸水深からリスクレベルを判定する
// 閾値: high > 2m, medium > 0.3m, low <= 0.3m
func CalculateTsunamiRiskLevel(depthMax float64) RiskLevel {
	if depthMax > 2.0 {
		return RiskLevelHigh
	} else if depthMax > 0.3 {
		return RiskLevelMedium
	} else if depthMax > 0 {
		return RiskLevelLow
	}
	return RiskLevelNone
}
