package external

// JSHISMeshInfo represents the GeoJSON response from J-SHIS API
type JSHISMeshInfo struct {
	Type     string          `json:"type"`
	Features []JSHISFeature  `json:"features"`
}

// JSHISFeature represents a single feature in the GeoJSON response
type JSHISFeature struct {
	Type       string           `json:"type"`
	Geometry   JSHISGeometry    `json:"geometry"`
	Properties JSHISProperties  `json:"properties"`
}

// JSHISGeometry represents the geometry of a feature
type JSHISGeometry struct {
	Type        string      `json:"type"`
	Coordinates interface{} `json:"coordinates"`
}

// JSHISProperties contains the risk data properties
type JSHISProperties struct {
	// MeshCode is the 3rd level mesh code
	MeshCode string `json:"MESH_CODE"`

	// SI6 is the probability of seismic intensity 6- or higher in 30 years (%)
	SI6 float64 `json:"SI6"`

	// SI6Upper is the probability of seismic intensity 6+ or higher in 30 years (%)
	SI6Upper float64 `json:"SI6_UPPER"`

	// SI7 is the probability of seismic intensity 7 in 30 years (%)
	SI7 float64 `json:"SI7"`

	// AVS30 is the average shear wave velocity in upper 30m (m/s)
	// Used for liquefaction risk estimation
	AVS30 float64 `json:"AVS30"`

	// PGV is the peak ground velocity (cm/s)
	PGV float64 `json:"PGV"`

	// AMP is the amplification factor
	AMP float64 `json:"AMP"`
}

// JSHISAreaInfo represents area information for J-SHIS queries
type JSHISAreaInfo struct {
	PrefCode    string `json:"pref_code"`
	PrefName    string `json:"pref_name"`
	MeshCodes   []string `json:"mesh_codes,omitempty"`
}

// Japan prefecture codes and names
var JSHISPrefectures = []JSHISAreaInfo{
	{PrefCode: "01", PrefName: "北海道"},
	{PrefCode: "02", PrefName: "青森県"},
	{PrefCode: "03", PrefName: "岩手県"},
	{PrefCode: "04", PrefName: "宮城県"},
	{PrefCode: "05", PrefName: "秋田県"},
	{PrefCode: "06", PrefName: "山形県"},
	{PrefCode: "07", PrefName: "福島県"},
	{PrefCode: "08", PrefName: "茨城県"},
	{PrefCode: "09", PrefName: "栃木県"},
	{PrefCode: "10", PrefName: "群馬県"},
	{PrefCode: "11", PrefName: "埼玉県"},
	{PrefCode: "12", PrefName: "千葉県"},
	{PrefCode: "13", PrefName: "東京都"},
	{PrefCode: "14", PrefName: "神奈川県"},
	{PrefCode: "15", PrefName: "新潟県"},
	{PrefCode: "16", PrefName: "富山県"},
	{PrefCode: "17", PrefName: "石川県"},
	{PrefCode: "18", PrefName: "福井県"},
	{PrefCode: "19", PrefName: "山梨県"},
	{PrefCode: "20", PrefName: "長野県"},
	{PrefCode: "21", PrefName: "岐阜県"},
	{PrefCode: "22", PrefName: "静岡県"},
	{PrefCode: "23", PrefName: "愛知県"},
	{PrefCode: "24", PrefName: "三重県"},
	{PrefCode: "25", PrefName: "滋賀県"},
	{PrefCode: "26", PrefName: "京都府"},
	{PrefCode: "27", PrefName: "大阪府"},
	{PrefCode: "28", PrefName: "兵庫県"},
	{PrefCode: "29", PrefName: "奈良県"},
	{PrefCode: "30", PrefName: "和歌山県"},
	{PrefCode: "31", PrefName: "鳥取県"},
	{PrefCode: "32", PrefName: "島根県"},
	{PrefCode: "33", PrefName: "岡山県"},
	{PrefCode: "34", PrefName: "広島県"},
	{PrefCode: "35", PrefName: "山口県"},
	{PrefCode: "36", PrefName: "徳島県"},
	{PrefCode: "37", PrefName: "香川県"},
	{PrefCode: "38", PrefName: "愛媛県"},
	{PrefCode: "39", PrefName: "高知県"},
	{PrefCode: "40", PrefName: "福岡県"},
	{PrefCode: "41", PrefName: "佐賀県"},
	{PrefCode: "42", PrefName: "長崎県"},
	{PrefCode: "43", PrefName: "熊本県"},
	{PrefCode: "44", PrefName: "大分県"},
	{PrefCode: "45", PrefName: "宮崎県"},
	{PrefCode: "46", PrefName: "鹿児島県"},
	{PrefCode: "47", PrefName: "沖縄県"},
}
