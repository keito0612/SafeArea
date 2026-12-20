package batch

import (
	"bytes"
	"fmt"
	"image/color"
	"image/png"
	"math"

	"app/internal/domain/model"
	"app/internal/infrastructure/external"
)

// TileAnalyzer analyzes hazard map tiles to extract risk information
type TileAnalyzer struct{}

// NewTileAnalyzer creates a new tile analyzer
func NewTileAnalyzer() *TileAnalyzer {
	return &TileAnalyzer{}
}

// FloodColorTable maps flood depth colors to depth values
// Based on hazard map legend
var FloodColorTable = []struct {
	Color    color.RGBA
	DepthMin float64
	DepthMax float64
}{
	{color.RGBA{R: 220, G: 122, B: 220, A: 255}, 10.0, 20.0},   // Purple: 10-20m
	{color.RGBA{R: 242, G: 133, B: 201, A: 255}, 5.0, 10.0},    // Pink: 5-10m
	{color.RGBA{R: 255, G: 40, B: 0, A: 255}, 3.0, 5.0},        // Red: 3-5m
	{color.RGBA{R: 255, G: 153, B: 0, A: 255}, 1.0, 3.0},       // Orange: 1-3m
	{color.RGBA{R: 255, G: 255, B: 0, A: 255}, 0.5, 1.0},       // Yellow: 0.5-1m
	{color.RGBA{R: 247, G: 245, B: 169, A: 255}, 0.0, 0.5},     // Light yellow: 0-0.5m
}

// TsunamiColorTable maps tsunami depth colors to depth values
var TsunamiColorTable = []struct {
	Color    color.RGBA
	DepthMin float64
	DepthMax float64
}{
	{color.RGBA{R: 220, G: 122, B: 220, A: 255}, 10.0, 20.0},  // Purple: 10m+
	{color.RGBA{R: 255, G: 40, B: 0, A: 255}, 5.0, 10.0},      // Red: 5-10m
	{color.RGBA{R: 255, G: 153, B: 0, A: 255}, 2.0, 5.0},      // Orange: 2-5m
	{color.RGBA{R: 255, G: 255, B: 0, A: 255}, 1.0, 2.0},      // Yellow: 1-2m
	{color.RGBA{R: 247, G: 245, B: 169, A: 255}, 0.3, 1.0},    // Light yellow: 0.3-1m
}

// LandslideColorTable maps landslide zone colors
var LandslideColorTable = []struct {
	Color         color.RGBA
	InSpecialArea bool
	InWarningArea bool
}{
	{color.RGBA{R: 165, G: 15, B: 21, A: 255}, true, true},   // Dark red: Special warning area
	{color.RGBA{R: 255, G: 255, B: 0, A: 255}, false, true},  // Yellow: Warning area
}

// AnalyzeFloodTile analyzes a flood hazard tile and returns flood risk data
func (a *TileAnalyzer) AnalyzeFloodTile(tileData []byte) (*model.FloodRisk, error) {
	if tileData == nil || len(tileData) == 0 {
		return nil, nil
	}

	img, err := png.Decode(bytes.NewReader(tileData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode PNG: %w", err)
	}

	maxDepth := 0.0
	hasData := false

	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.At(x, y)
			r, g, b, alpha := c.RGBA()

			if alpha < 128*256 {
				continue
			}

			for _, fc := range FloodColorTable {
				if colorMatches(uint8(r>>8), uint8(g>>8), uint8(b>>8), fc.Color) {
					hasData = true
					if fc.DepthMax > maxDepth {
						maxDepth = fc.DepthMax
					}
					break
				}
			}
		}
	}

	if !hasData {
		return nil, nil
	}

	level := model.CalculateFloodRiskLevel(maxDepth)
	desc := generateFloodDescription(maxDepth, level)

	return &model.FloodRisk{
		Level:       level,
		DepthMax:    maxDepth,
		Description: desc,
	}, nil
}

// AnalyzeTsunamiTile analyzes a tsunami hazard tile and returns tsunami risk data
func (a *TileAnalyzer) AnalyzeTsunamiTile(tileData []byte) (*model.TsunamiRisk, error) {
	if tileData == nil || len(tileData) == 0 {
		return nil, nil
	}

	img, err := png.Decode(bytes.NewReader(tileData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode PNG: %w", err)
	}

	maxDepth := 0.0
	hasData := false

	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.At(x, y)
			r, g, b, alpha := c.RGBA()

			if alpha < 128*256 {
				continue
			}

			for _, tc := range TsunamiColorTable {
				if colorMatches(uint8(r>>8), uint8(g>>8), uint8(b>>8), tc.Color) {
					hasData = true
					if tc.DepthMax > maxDepth {
						maxDepth = tc.DepthMax
					}
					break
				}
			}
		}
	}

	if !hasData {
		return nil, nil
	}

	level := model.CalculateTsunamiRiskLevel(maxDepth)
	desc := generateTsunamiDescription(maxDepth, level)

	return &model.TsunamiRisk{
		Level:       level,
		DepthMax:    maxDepth,
		Description: desc,
	}, nil
}

// AnalyzeLandslideTile analyzes a landslide hazard tile and returns landslide risk data
func (a *TileAnalyzer) AnalyzeLandslideTile(tileData []byte) (*model.LandslideRisk, error) {
	if tileData == nil || len(tileData) == 0 {
		return nil, nil
	}

	img, err := png.Decode(bytes.NewReader(tileData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode PNG: %w", err)
	}

	inSpecialArea := false
	inWarningArea := false

	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := img.At(x, y)
			r, g, b, alpha := c.RGBA()

			if alpha < 128*256 {
				continue
			}

			for _, lc := range LandslideColorTable {
				if colorMatches(uint8(r>>8), uint8(g>>8), uint8(b>>8), lc.Color) {
					if lc.InSpecialArea {
						inSpecialArea = true
					}
					if lc.InWarningArea {
						inWarningArea = true
					}
					break
				}
			}
		}
	}

	if !inWarningArea && !inSpecialArea {
		return nil, nil
	}

	level := model.CalculateLandslideRiskLevel(inSpecialArea, inWarningArea)
	desc := generateLandslideDescription(inSpecialArea, inWarningArea, level)

	return &model.LandslideRisk{
		Level:         level,
		InWarningArea: inWarningArea,
		InSpecialArea: inSpecialArea,
		Description:   desc,
	}, nil
}

// AnalyzeAllHazards analyzes all hazard types for given tile data
func (a *TileAnalyzer) AnalyzeAllHazards(
	floodTile, tsunamiTile, landslideTile []byte,
) (*model.FloodRisk, *model.TsunamiRisk, *model.LandslideRisk, error) {
	flood, err := a.AnalyzeFloodTile(floodTile)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("flood analysis failed: %w", err)
	}

	tsunami, err := a.AnalyzeTsunamiTile(tsunamiTile)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("tsunami analysis failed: %w", err)
	}

	landslide, err := a.AnalyzeLandslideTile(landslideTile)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("landslide analysis failed: %w", err)
	}

	return flood, tsunami, landslide, nil
}

// colorMatches checks if two colors are approximately equal
func colorMatches(r, g, b uint8, target color.RGBA) bool {
	const threshold = 30

	return math.Abs(float64(r)-float64(target.R)) < threshold &&
		math.Abs(float64(g)-float64(target.G)) < threshold &&
		math.Abs(float64(b)-float64(target.B)) < threshold
}

func generateFloodDescription(depth float64, level model.RiskLevel) string {
	switch level {
	case model.RiskLevelHigh:
		return fmt.Sprintf("浸水想定区域（最大浸水深: %.1fm以上）", depth)
	case model.RiskLevelMedium:
		return fmt.Sprintf("浸水想定区域（最大浸水深: 約%.1fm）", depth)
	case model.RiskLevelLow:
		return fmt.Sprintf("浸水想定区域（最大浸水深: %.1fm未満）", depth)
	default:
		return "洪水リスクデータなし"
	}
}

func generateTsunamiDescription(depth float64, level model.RiskLevel) string {
	switch level {
	case model.RiskLevelHigh:
		return fmt.Sprintf("津波浸水想定区域（最大浸水深: %.1fm以上）", depth)
	case model.RiskLevelMedium:
		return fmt.Sprintf("津波浸水想定区域（最大浸水深: 約%.1fm）", depth)
	case model.RiskLevelLow:
		return fmt.Sprintf("津波浸水想定区域（最大浸水深: %.1fm未満）", depth)
	default:
		return "津波リスクデータなし"
	}
}

func generateLandslideDescription(inSpecialArea, inWarningArea bool, level model.RiskLevel) string {
	if inSpecialArea {
		return "土砂災害特別警戒区域（レッドゾーン）"
	}
	if inWarningArea {
		return "土砂災害警戒区域（イエローゾーン）"
	}
	return "土砂災害リスクデータなし"
}

// MeshToTiles converts a mesh code to a list of tile coordinates that cover it
func MeshToTiles(meshCode string, zoom int) []external.TileCoordinate {
	// Get mesh bounds
	minLat, maxLat, minLng, maxLng := meshCodeToBounds(meshCode)

	var tiles []external.TileCoordinate
	tileSet := make(map[string]bool)

	// Sample points within the mesh and convert to tiles
	latStep := (maxLat - minLat) / 4
	lngStep := (maxLng - minLng) / 4

	for lat := minLat; lat <= maxLat; lat += latStep {
		for lng := minLng; lng <= maxLng; lng += lngStep {
			tile := external.LatLngToTile(lat, lng, zoom)
			key := fmt.Sprintf("%d/%d/%d", tile.Z, tile.X, tile.Y)
			if !tileSet[key] {
				tileSet[key] = true
				tiles = append(tiles, tile)
			}
		}
	}

	return tiles
}

// meshCodeToBounds converts a mesh code to lat/lng bounds
func meshCodeToBounds(meshCode string) (minLat, maxLat, minLng, maxLng float64) {
	if len(meshCode) < 4 {
		return 0, 0, 0, 0
	}

	// First level mesh (4 digits)
	lat1 := float64(meshCode[0]-'0')*10 + float64(meshCode[1]-'0')
	lng1 := float64(meshCode[2]-'0')*10 + float64(meshCode[3]-'0')

	minLat = lat1 * 2 / 3
	maxLat = minLat + 2.0/3.0
	minLng = lng1 + 100
	maxLng = minLng + 1.0

	if len(meshCode) >= 6 {
		// Second level mesh (2 more digits)
		lat2 := float64(meshCode[4] - '0')
		lng2 := float64(meshCode[5] - '0')

		latStep := 2.0 / 3.0 / 8.0
		lngStep := 1.0 / 8.0

		minLat = minLat + lat2*latStep
		maxLat = minLat + latStep
		minLng = minLng + lng2*lngStep
		maxLng = minLng + lngStep
	}

	if len(meshCode) >= 8 {
		// Third level mesh (2 more digits)
		lat3 := float64(meshCode[6] - '0')
		lng3 := float64(meshCode[7] - '0')

		latStep := 2.0 / 3.0 / 8.0 / 10.0
		lngStep := 1.0 / 8.0 / 10.0

		minLat = minLat + lat3*latStep
		maxLat = minLat + latStep
		minLng = minLng + lng3*lngStep
		maxLng = minLng + lngStep
	}

	return minLat, maxLat, minLng, maxLng
}
