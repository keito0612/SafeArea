package util

import (
	"fmt"
	"math"
	"strconv"
)

// LatLngToMeshCode は緯度経度から3次メッシュコード（8桁）を計算する
// 日本測地系の地域メッシュコードを計算（JIS X 0410準拠）
func LatLngToMeshCode(lat, lng float64) string {
	// 1次メッシュコード（4桁）
	// 緯度を1.5倍して整数部を取得
	lat1 := int(lat * 1.5)
	// 経度から100を引いた整数部を取得
	lng1 := int(lng - 100)

	// 2次メッシュコード（2桁）
	// 1次メッシュの残りを8分割
	lat2 := int((lat*1.5 - float64(lat1)) * 8)
	lng2 := int((lng - 100 - float64(lng1)) * 8)

	// 3次メッシュコード（2桁）
	// 2次メッシュの残りを10分割
	lat3 := int(((lat*1.5-float64(lat1))*8 - float64(lat2)) * 10)
	lng3 := int(((lng-100-float64(lng1))*8 - float64(lng2)) * 10)

	return fmt.Sprintf("%02d%02d%d%d%d%d", lat1, lng1, lat2, lng2, lat3, lng3)
}

// MeshCodeToLatLng はメッシュコードから中心緯度経度を計算する
// 8桁の3次メッシュコードを受け取り、そのメッシュの中心座標を返す
func MeshCodeToLatLng(meshCode string) (lat, lng float64, err error) {
	if len(meshCode) != 8 {
		return 0, 0, fmt.Errorf("invalid mesh code length: expected 8, got %d", len(meshCode))
	}

	// 1次メッシュコード（最初の4桁）
	lat1, err := strconv.Atoi(meshCode[0:2])
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lat1: %w", err)
	}
	lng1, err := strconv.Atoi(meshCode[2:4])
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lng1: %w", err)
	}

	// 2次メッシュコード（5-6桁目）
	lat2, err := strconv.Atoi(string(meshCode[4]))
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lat2: %w", err)
	}
	lng2, err := strconv.Atoi(string(meshCode[5]))
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lng2: %w", err)
	}

	// 3次メッシュコード（7-8桁目）
	lat3, err := strconv.Atoi(string(meshCode[6]))
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lat3: %w", err)
	}
	lng3, err := strconv.Atoi(string(meshCode[7]))
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse lng3: %w", err)
	}

	// メッシュの中心座標を計算
	// 3次メッシュの1辺は約1km（緯度方向30秒、経度方向45秒）
	// 中心座標なので0.5を加算
	lat = (float64(lat1) + (float64(lat2)+float64(lat3)/10+0.05)/8) / 1.5
	lng = float64(lng1) + 100 + (float64(lng2)+float64(lng3)/10+0.05)/8

	return lat, lng, nil
}

// GetNeighborMeshCodes は指定したメッシュコードの周囲8方向のメッシュコードを取得する
func GetNeighborMeshCodes(meshCode string) ([]string, error) {
	lat, lng, err := MeshCodeToLatLng(meshCode)
	if err != nil {
		return nil, err
	}

	// 3次メッシュの1辺のサイズ（度）
	latStep := 30.0 / 3600.0  // 30秒 = 1/120度
	lngStep := 45.0 / 3600.0  // 45秒 = 1/80度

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

// CalculateMeshDistance は2つのメッシュコード間の距離（km）を概算する
func CalculateMeshDistance(meshCode1, meshCode2 string) (float64, error) {
	lat1, lng1, err := MeshCodeToLatLng(meshCode1)
	if err != nil {
		return 0, err
	}
	lat2, lng2, err := MeshCodeToLatLng(meshCode2)
	if err != nil {
		return 0, err
	}

	// Haversine formula
	const earthRadius = 6371.0 // km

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
