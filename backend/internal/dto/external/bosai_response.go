// Package external は外部APIのDTO（Data Transfer Object）を定義する
package external

// BosaiDisasterResponse は防災科研災害事例データベースAPIのレスポンス構造体
// 提供元: 国立研究開発法人 防災科学技術研究所（NIED）
// API仕様: https://dstr.mhr.bosai.go.jp/dedb/API.html
type BosaiDisasterResponse struct {
	Features              []BosaiFeature `json:"features"`
	ExceededTransferLimit bool           `json:"exceededTransferLimit"`
}

// BosaiFeature は災害データの1件を表す
type BosaiFeature struct {
	Attributes BosaiAttributes `json:"attributes"`
}

// BosaiAttributes は災害データの属性を表す
// 防災科研 災害事例データベースAPI（ArcGIS REST API）のフィールドに対応
type BosaiAttributes struct {
	ObjectID     int64  `json:"OBJECTID"`      // レコードID
	DisasterName string `json:"SAIGAI_MEISYO"` // 災害名称
	DisasterType int    `json:"SAIGAI_SYURUI"` // 災害種類（1:地震, 2:津波, 3:火山, 4:風水害, etc.）
	Year         int    `json:"SAIGAI_YEAR"`   // 発生年
	Prefecture   string `json:"BASHO_KEN"`     // 都道府県
	City         string `json:"BASHO_SHI"`     // 市区町村
	CityCode     string `json:"CHIDAN_CODE"`   // 地方公共団体コード
}

// 災害種類コード
const (
	BosaiDisasterTypeEarthquake = 1  // 地震
	BosaiDisasterTypeTsunami    = 2  // 津波
	BosaiDisasterTypeVolcano    = 3  // 火山
	BosaiDisasterTypeFlood      = 4  // 風水害
	BosaiDisasterTypeLandslide  = 5  // 土砂災害
	BosaiDisasterTypeSnow       = 16 // 雪害
)
