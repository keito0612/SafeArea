package response

type Coordinates struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type RiskItem struct {
	Type        string `json:"type"`
	Level       string `json:"level"`
	Description string `json:"description"`
}

type SearchResponse struct {
	Address              string      `json:"address"`
	Coordinates          Coordinates `json:"coordinates"`
	OverallRisk          string      `json:"overall_risk"`
	Risks                []RiskItem  `json:"risks"`
	Tags                 []string    `json:"tags"`
	DisasterHistoryCount int         `json:"disaster_history_count"`
}
