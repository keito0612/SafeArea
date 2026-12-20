package response

type DisasterItem struct {
	ID     int64  `json:"id"`
	Type   string `json:"type"`
	Name   string `json:"name"`
	Year   int    `json:"year"`
	Damage string `json:"damage"`
}

type DisasterHistoryResponse struct {
	Disasters []DisasterItem `json:"disasters"`
}
