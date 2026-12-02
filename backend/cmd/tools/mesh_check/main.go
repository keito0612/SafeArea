package main

import (
	"fmt"

	"github.com/isobekeito/safearea/internal/util"
)

func main() {
	// API返却座標
	code := util.LatLngToMeshCode(35.661812, 139.792038)
	fmt.Printf("API座標のメッシュコード: %s\n", code)

	// サンプルデータの座標
	code2 := util.LatLngToMeshCode(35.655, 139.793)
	fmt.Printf("サンプル座標のメッシュコード: %s\n", code2)
}
