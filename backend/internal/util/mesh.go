package util

import (
	"fmt"
	"math"
	"strconv"
)

func LatLngToMeshCode(lat, lng float64) string {
	lat1 := int(lat * 1.5)
	lng1 := int(lng - 100)
	lat2 := int((lat*1.5 - float64(lat1)) * 8)
	lng2 := int((lng - 100 - float64(lng1)) * 8)
	lat3 := int(((lat*1.5-float64(lat1))*8 - float64(lat2)) * 10)
	lng3 := int(((lng-100-float64(lng1))*8 - float64(lng2)) * 10)

	return fmt.Sprintf("%02d%02d%d%d%d%d", lat1, lng1, lat2, lng2, lat3, lng3)
}

func MeshCodeToLatLng(meshCode string) (lat, lng float64, err error) {
	if len(meshCode) != 8 {
		return 0, 0, fmt.Errorf("invalid mesh code length: expected 8, got %d", len(meshCode))
	}

	lat1, err := strconv.Atoi(meshCode[0:2])
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lat1: %w", err)
	}
	lng1, err := strconv.Atoi(meshCode[2:4])
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lng1: %w", err)
	}

	lat2, err := strconv.Atoi(string(meshCode[4]))
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lat2: %w", err)
	}
	lng2, err := strconv.Atoi(string(meshCode[5]))
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lng2: %w", err)
	}

	lat3, err := strconv.Atoi(string(meshCode[6]))
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lat3: %w", err)
	}
	lng3, err := strconv.Atoi(string(meshCode[7]))
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lng3: %w", err)
	}

	lat = (float64(lat1) + (float64(lat2)+float64(lat3)/10+0.05)/8) / 1.5
	lng = float64(lng1) + 100 + (float64(lng2)+float64(lng3)/10+0.05)/8

	return lat, lng, nil
}

func GetNeighborMeshCodes(meshCode string) ([]string, error) {
	lat, lng, err := MeshCodeToLatLng(meshCode)
	if err != nil {
		return nil, err
	}

	latStep := 30.0 / 3600.0
	lngStep := 45.0 / 3600.0

	neighbors := make([]string, 0, 8)
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			neighborLat := lat + float64(dy)*latStep
			neighborLng := lng + float64(dx)*lngStep
			neighbors = append(neighbors, LatLngToMeshCode(neighborLat, neighborLng))
		}
	}

	return neighbors, nil
}

func CalculateMeshDistance(meshCode1, meshCode2 string) (float64, error) {
	lat1, lng1, err := MeshCodeToLatLng(meshCode1)
	if err != nil {
		return 0, err
	}
	lat2, lng2, err := MeshCodeToLatLng(meshCode2)
	if err != nil {
		return 0, err
	}

	const earthRadius = 6371.0

	lat1Rad := lat1 * math.Pi / 180
	lat2Rad := lat2 * math.Pi / 180
	deltaLat := (lat2 - lat1) * math.Pi / 180
	deltaLng := (lng2 - lng1) * math.Pi / 180

	a := math.Sin(deltaLat/2)*math.Sin(deltaLat/2) +
		math.Cos(lat1Rad)*math.Cos(lat2Rad)*
			math.Sin(deltaLng/2)*math.Sin(deltaLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c, nil
}

func ExtractPrefectureCode(addressCode string) string {
	if len(addressCode) >= 2 {
		return addressCode[:2]
	}
	return ""
}

// 都道府県名とコードのマッピング
var prefectureCodeMap = map[string]string{
	"北海道":   "01",
	"青森県":   "02",
	"岩手県":   "03",
	"宮城県":   "04",
	"秋田県":   "05",
	"山形県":   "06",
	"福島県":   "07",
	"茨城県":   "08",
	"栃木県":   "09",
	"群馬県":   "10",
	"埼玉県":   "11",
	"千葉県":   "12",
	"東京都":   "13",
	"神奈川県": "14",
	"新潟県":   "15",
	"富山県":   "16",
	"石川県":   "17",
	"福井県":   "18",
	"山梨県":   "19",
	"長野県":   "20",
	"岐阜県":   "21",
	"静岡県":   "22",
	"愛知県":   "23",
	"三重県":   "24",
	"滋賀県":   "25",
	"京都府":   "26",
	"大阪府":   "27",
	"兵庫県":   "28",
	"奈良県":   "29",
	"和歌山県": "30",
	"鳥取県":   "31",
	"島根県":   "32",
	"岡山県":   "33",
	"広島県":   "34",
	"山口県":   "35",
	"徳島県":   "36",
	"香川県":   "37",
	"愛媛県":   "38",
	"高知県":   "39",
	"福岡県":   "40",
	"佐賀県":   "41",
	"長崎県":   "42",
	"熊本県":   "43",
	"大分県":   "44",
	"宮崎県":   "45",
	"鹿児島県": "46",
	"沖縄県":   "47",
}

// ExtractPrefectureCodeFromAddress は住所文字列から都道府県コードを抽出します
func ExtractPrefectureCodeFromAddress(address string) string {
	if address == "" {
		return ""
	}

	// 都道府県名とマッチするか確認
	for prefName, code := range prefectureCodeMap {
		if len(address) >= len(prefName) && address[:len(prefName)] == prefName {
			return code
		}
	}
	return ""
}
