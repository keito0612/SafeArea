package util

import (
	"math"
	"testing"
)

func TestLatLngToMeshCode(t *testing.T) {
	tests := []struct {
		name     string
		lat      float64
		lng      float64
		expected string
	}{
		{
			name:     "東京駅付近",
			lat:      35.6812,
			lng:      139.7671,
			expected: "53394611",
		},
		{
			name:     "江東区豊洲付近",
			lat:      35.655,
			lng:      139.793,
			expected: "53393683",
		},
		{
			name:     "大阪駅付近",
			lat:      34.7024,
			lng:      135.4959,
			expected: "52350349",
		},
		{
			name:     "札幌駅付近",
			lat:      43.0687,
			lng:      141.3509,
			expected: "64414288",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := LatLngToMeshCode(tt.lat, tt.lng)
			if result != tt.expected {
				t.Errorf("LatLngToMeshCode(%f, %f) = %s, expected %s", tt.lat, tt.lng, result, tt.expected)
			}
		})
	}
}

func TestMeshCodeToLatLng(t *testing.T) {
	tests := []struct {
		name        string
		meshCode    string
		expectedLat float64
		expectedLng float64
		wantErr     bool
	}{
		{
			name:        "東京駅付近のメッシュ",
			meshCode:    "53394611",
			expectedLat: 35.683,
			expectedLng: 139.7687,
			wantErr:     false,
		},
		{
			name:        "無効なメッシュコード（短い）",
			meshCode:    "5339461",
			expectedLat: 0,
			expectedLng: 0,
			wantErr:     true,
		},
		{
			name:        "無効なメッシュコード（長い）",
			meshCode:    "533946111",
			expectedLat: 0,
			expectedLng: 0,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lat, lng, err := MeshCodeToLatLng(tt.meshCode)
			if (err != nil) != tt.wantErr {
				t.Errorf("MeshCodeToLatLng(%s) error = %v, wantErr %v", tt.meshCode, err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if math.Abs(lat-tt.expectedLat) > 0.01 {
					t.Errorf("MeshCodeToLatLng(%s) lat = %f, expected %f", tt.meshCode, lat, tt.expectedLat)
				}
				if math.Abs(lng-tt.expectedLng) > 0.01 {
					t.Errorf("MeshCodeToLatLng(%s) lng = %f, expected %f", tt.meshCode, lng, tt.expectedLng)
				}
			}
		})
	}
}

func TestLatLngToMeshCodeAndBack(t *testing.T) {
	tests := []struct {
		name string
		lat  float64
		lng  float64
	}{
		{
			name: "東京",
			lat:  35.6812,
			lng:  139.7671,
		},
		{
			name: "大阪",
			lat:  34.7024,
			lng:  135.4959,
		},
		{
			name: "名古屋",
			lat:  35.1815,
			lng:  136.9066,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meshCode := LatLngToMeshCode(tt.lat, tt.lng)
			lat, lng, err := MeshCodeToLatLng(meshCode)
			if err != nil {
				t.Errorf("MeshCodeToLatLng(%s) unexpected error: %v", meshCode, err)
				return
			}
			if math.Abs(lat-tt.lat) > 0.01 || math.Abs(lng-tt.lng) > 0.01 {
				t.Errorf("Round trip failed: original (%f, %f) -> mesh %s -> (%f, %f)",
					tt.lat, tt.lng, meshCode, lat, lng)
			}
		})
	}
}

func TestGetNeighborMeshCodes(t *testing.T) {
	meshCode := "53394611"
	neighbors, err := GetNeighborMeshCodes(meshCode)
	if err != nil {
		t.Errorf("GetNeighborMeshCodes(%s) unexpected error: %v", meshCode, err)
		return
	}

	if len(neighbors) != 8 {
		t.Errorf("GetNeighborMeshCodes(%s) returned %d neighbors, expected 8", meshCode, len(neighbors))
	}

	for _, n := range neighbors {
		if n == meshCode {
			t.Errorf("GetNeighborMeshCodes(%s) should not include the original mesh code", meshCode)
		}
	}
}

func TestCalculateMeshDistance(t *testing.T) {
	meshCode1 := "53394611"
	meshCode2 := "53394612"

	distance, err := CalculateMeshDistance(meshCode1, meshCode2)
	if err != nil {
		t.Errorf("CalculateMeshDistance(%s, %s) unexpected error: %v", meshCode1, meshCode2, err)
		return
	}

	if distance < 0.5 || distance > 2.0 {
		t.Errorf("CalculateMeshDistance(%s, %s) = %f km, expected around 1 km", meshCode1, meshCode2, distance)
	}
}

func TestExtractPrefectureCode(t *testing.T) {
	tests := []struct {
		name        string
		addressCode string
		expected    string
	}{
		{
			name:        "valid code",
			addressCode: "13101",
			expected:    "13",
		},
		{
			name:        "short code",
			addressCode: "1",
			expected:    "",
		},
		{
			name:        "empty",
			addressCode: "",
			expected:    "",
		},
		{
			name:        "exactly 2 chars",
			addressCode: "13",
			expected:    "13",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractPrefectureCode(tt.addressCode)
			if result != tt.expected {
				t.Errorf("ExtractPrefectureCode(%s) = %s, expected %s", tt.addressCode, result, tt.expected)
			}
		})
	}
}

func TestExtractPrefectureCodeFromAddress(t *testing.T) {
	tests := []struct {
		name     string
		address  string
		expected string
	}{
		{
			name:     "東京都",
			address:  "東京都渋谷区",
			expected: "13",
		},
		{
			name:     "大阪府",
			address:  "大阪府大阪市北区",
			expected: "27",
		},
		{
			name:     "北海道",
			address:  "北海道札幌市中央区",
			expected: "01",
		},
		{
			name:     "京都府",
			address:  "京都府京都市",
			expected: "26",
		},
		{
			name:     "神奈川県",
			address:  "神奈川県横浜市",
			expected: "14",
		},
		{
			name:     "兵庫県",
			address:  "兵庫県神戸市",
			expected: "28",
		},
		{
			name:     "empty",
			address:  "",
			expected: "",
		},
		{
			name:     "invalid",
			address:  "渋谷区",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractPrefectureCodeFromAddress(tt.address)
			if result != tt.expected {
				t.Errorf("ExtractPrefectureCodeFromAddress(%s) = %s, expected %s", tt.address, result, tt.expected)
			}
		})
	}
}
