package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/isobekeito/safearea/internal/domain/model"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "jshis":
		handleJSHIS()
	case "hazardmap":
		handleHazardmap()
	case "merge":
		handleMerge()
	case "sample":
		handleSample()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Usage: convert_risk_data <command> [options]

Commands:
  jshis      Convert J-SHIS CSV data to JSON
  hazardmap  Convert hazardmap GeoJSON data to JSON
  merge      Merge multiple JSON files into one
  sample     Generate sample risk data JSON for testing

Examples:
  # Convert J-SHIS earthquake data
  convert_risk_data jshis --input=jshis_earthquake.csv --output=data/earthquake.json --type=earthquake

  # Convert J-SHIS liquefaction data
  convert_risk_data jshis --input=jshis_liquefaction.csv --output=data/liquefaction.json --type=liquefaction

  # Merge all data files
  convert_risk_data merge --earthquake=data/earthquake.json --liquefaction=data/liquefaction.json --output=data/risk_data.json

  # Generate sample data for testing
  convert_risk_data sample --output=data/risk_data.json`)
}

// handleJSHIS はJ-SHISデータを変換する
func handleJSHIS() {
	fs := flag.NewFlagSet("jshis", flag.ExitOnError)
	input := fs.String("input", "", "Input CSV file path")
	output := fs.String("output", "", "Output JSON file path")
	dataType := fs.String("type", "earthquake", "Data type (earthquake or liquefaction)")

	if err := fs.Parse(os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing flags: %v\n", err)
		os.Exit(1)
	}

	if *input == "" || *output == "" {
		fmt.Fprintln(os.Stderr, "Both --input and --output are required")
		fs.PrintDefaults()
		os.Exit(1)
	}

	var err error
	switch *dataType {
	case "earthquake":
		err = convertJSHISEarthquake(*input, *output)
	case "liquefaction":
		err = convertJSHISLiquefaction(*input, *output)
	default:
		fmt.Fprintf(os.Stderr, "Unknown data type: %s\n", *dataType)
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully converted %s to %s\n", *input, *output)
}

// convertJSHISEarthquake はJ-SHISの地震データを変換する
// CSVフォーマット（想定）: mesh_code, si6_prob_30year
func convertJSHISEarthquake(inputPath, outputPath string) error {
	file, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// ヘッダーをスキップ
	if _, err := reader.Read(); err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}

	result := make(map[string]*model.MeshRiskData)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read record: %w", err)
		}

		if len(record) < 2 {
			continue
		}

		meshCode := strings.TrimSpace(record[0])
		prob, err := strconv.ParseFloat(strings.TrimSpace(record[1]), 64)
		if err != nil {
			continue
		}

		level := model.CalculateEarthquakeRiskLevel(prob)
		description := fmt.Sprintf("30年以内に震度6弱以上の確率: %.1f%%", prob)

		result[meshCode] = &model.MeshRiskData{
			MeshCode: meshCode,
			Earthquake: &model.EarthquakeRiskInfo{
				Level:         level,
				SI6Prob30Year: prob,
				Description:   description,
			},
		}
	}

	return writeJSON(outputPath, result)
}

// convertJSHISLiquefaction はJ-SHISの液状化データを変換する
// CSVフォーマット（想定）: mesh_code, pl_value
func convertJSHISLiquefaction(inputPath, outputPath string) error {
	file, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// ヘッダーをスキップ
	if _, err := reader.Read(); err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}

	result := make(map[string]*model.MeshRiskData)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read record: %w", err)
		}

		if len(record) < 2 {
			continue
		}

		meshCode := strings.TrimSpace(record[0])
		plValue, err := strconv.ParseFloat(strings.TrimSpace(record[1]), 64)
		if err != nil {
			continue
		}

		level := model.CalculateLiquefactionRiskLevel(plValue)
		var description string
		switch level {
		case model.RiskLevelHigh:
			description = "液状化の可能性が高い"
		case model.RiskLevelMedium:
			description = "液状化の可能性がある"
		default:
			description = "液状化の可能性は低い"
		}

		result[meshCode] = &model.MeshRiskData{
			MeshCode: meshCode,
			Liquefaction: &model.LiquefactionRisk{
				Level:       level,
				PLValue:     plValue,
				Description: description,
			},
		}
	}

	return writeJSON(outputPath, result)
}

// handleHazardmap はハザードマップデータを変換する
func handleHazardmap() {
	fs := flag.NewFlagSet("hazardmap", flag.ExitOnError)
	flood := fs.String("flood", "", "Flood GeoJSON file path")
	landslide := fs.String("landslide", "", "Landslide GeoJSON file path")
	tsunami := fs.String("tsunami", "", "Tsunami GeoJSON file path")
	output := fs.String("output", "", "Output JSON file path")

	if err := fs.Parse(os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing flags: %v\n", err)
		os.Exit(1)
	}

	if *output == "" {
		fmt.Fprintln(os.Stderr, "--output is required")
		fs.PrintDefaults()
		os.Exit(1)
	}

	result := make(map[string]*model.MeshRiskData)

	// 洪水データの変換
	if *flood != "" {
		if err := convertFloodData(*flood, result); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to convert flood data: %v\n", err)
		}
	}

	// 土砂災害データの変換
	if *landslide != "" {
		if err := convertLandslideData(*landslide, result); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to convert landslide data: %v\n", err)
		}
	}

	// 津波データの変換
	if *tsunami != "" {
		if err := convertTsunamiData(*tsunami, result); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to convert tsunami data: %v\n", err)
		}
	}

	if err := writeJSON(*output, result); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully converted hazardmap data to %s\n", *output)
}

// GeoJSONFeatureCollection はGeoJSONの構造
type GeoJSONFeatureCollection struct {
	Type     string           `json:"type"`
	Features []GeoJSONFeature `json:"features"`
}

type GeoJSONFeature struct {
	Type       string                 `json:"type"`
	Geometry   GeoJSONGeometry        `json:"geometry"`
	Properties map[string]interface{} `json:"properties"`
}

type GeoJSONGeometry struct {
	Type        string          `json:"type"`
	Coordinates json.RawMessage `json:"coordinates"`
}

// convertFloodData は洪水データを変換する
func convertFloodData(inputPath string, result map[string]*model.MeshRiskData) error {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var fc GeoJSONFeatureCollection
	if err := json.Unmarshal(data, &fc); err != nil {
		return fmt.Errorf("failed to parse GeoJSON: %w", err)
	}

	for _, feature := range fc.Features {
		meshCode, ok := feature.Properties["mesh_code"].(string)
		if !ok {
			continue
		}

		depthMax := 0.0
		if d, ok := feature.Properties["depth_max"].(float64); ok {
			depthMax = d
		}

		level := model.CalculateFloodRiskLevel(depthMax)
		var description string
		if depthMax > 0 {
			description = fmt.Sprintf("浸水想定: %.1fm未満", depthMax)
		} else {
			description = "浸水想定区域外"
		}

		if _, exists := result[meshCode]; !exists {
			result[meshCode] = &model.MeshRiskData{MeshCode: meshCode}
		}
		result[meshCode].Flood = &model.FloodRisk{
			Level:       level,
			DepthMax:    depthMax,
			Description: description,
		}
	}

	return nil
}

// convertLandslideData は土砂災害データを変換する
func convertLandslideData(inputPath string, result map[string]*model.MeshRiskData) error {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var fc GeoJSONFeatureCollection
	if err := json.Unmarshal(data, &fc); err != nil {
		return fmt.Errorf("failed to parse GeoJSON: %w", err)
	}

	for _, feature := range fc.Features {
		meshCode, ok := feature.Properties["mesh_code"].(string)
		if !ok {
			continue
		}

		inWarningArea := false
		if w, ok := feature.Properties["in_warning_area"].(bool); ok {
			inWarningArea = w
		}

		inSpecialArea := false
		if s, ok := feature.Properties["in_special_area"].(bool); ok {
			inSpecialArea = s
		}

		level := model.CalculateLandslideRiskLevel(inSpecialArea, inWarningArea)
		var description string
		if inSpecialArea {
			description = "土砂災害特別警戒区域内"
		} else if inWarningArea {
			description = "土砂災害警戒区域内"
		} else {
			description = "警戒区域外"
		}

		if _, exists := result[meshCode]; !exists {
			result[meshCode] = &model.MeshRiskData{MeshCode: meshCode}
		}
		result[meshCode].Landslide = &model.LandslideRisk{
			Level:         level,
			InWarningArea: inWarningArea,
			InSpecialArea: inSpecialArea,
			Description:   description,
		}
	}

	return nil
}

// convertTsunamiData は津波データを変換する
func convertTsunamiData(inputPath string, result map[string]*model.MeshRiskData) error {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	var fc GeoJSONFeatureCollection
	if err := json.Unmarshal(data, &fc); err != nil {
		return fmt.Errorf("failed to parse GeoJSON: %w", err)
	}

	for _, feature := range fc.Features {
		meshCode, ok := feature.Properties["mesh_code"].(string)
		if !ok {
			continue
		}

		depthMax := 0.0
		if d, ok := feature.Properties["depth_max"].(float64); ok {
			depthMax = d
		}

		level := model.CalculateTsunamiRiskLevel(depthMax)
		var description string
		if depthMax > 0 {
			description = fmt.Sprintf("津波浸水想定: %.1fm未満", depthMax)
		} else {
			description = "津波浸水想定区域外"
		}

		if _, exists := result[meshCode]; !exists {
			result[meshCode] = &model.MeshRiskData{MeshCode: meshCode}
		}
		result[meshCode].Tsunami = &model.TsunamiRisk{
			Level:       level,
			DepthMax:    depthMax,
			Description: description,
		}
	}

	return nil
}

// handleMerge は複数のJSONファイルをマージする
func handleMerge() {
	fs := flag.NewFlagSet("merge", flag.ExitOnError)
	earthquake := fs.String("earthquake", "", "Earthquake JSON file path")
	liquefaction := fs.String("liquefaction", "", "Liquefaction JSON file path")
	flood := fs.String("flood", "", "Flood JSON file path")
	landslide := fs.String("landslide", "", "Landslide JSON file path")
	tsunami := fs.String("tsunami", "", "Tsunami JSON file path")
	output := fs.String("output", "", "Output JSON file path")

	if err := fs.Parse(os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing flags: %v\n", err)
		os.Exit(1)
	}

	if *output == "" {
		fmt.Fprintln(os.Stderr, "--output is required")
		fs.PrintDefaults()
		os.Exit(1)
	}

	result := make(map[string]*model.MeshRiskData)

	// 各ファイルをマージ
	files := map[string]string{
		"earthquake":   *earthquake,
		"liquefaction": *liquefaction,
		"flood":        *flood,
		"landslide":    *landslide,
		"tsunami":      *tsunami,
	}

	for dataType, path := range files {
		if path == "" {
			continue
		}

		data, err := loadJSON(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to load %s: %v\n", dataType, err)
			continue
		}

		for meshCode, riskData := range data {
			if _, exists := result[meshCode]; !exists {
				result[meshCode] = &model.MeshRiskData{MeshCode: meshCode}
			}

			switch dataType {
			case "earthquake":
				if riskData.Earthquake != nil {
					result[meshCode].Earthquake = riskData.Earthquake
				}
			case "liquefaction":
				if riskData.Liquefaction != nil {
					result[meshCode].Liquefaction = riskData.Liquefaction
				}
			case "flood":
				if riskData.Flood != nil {
					result[meshCode].Flood = riskData.Flood
				}
			case "landslide":
				if riskData.Landslide != nil {
					result[meshCode].Landslide = riskData.Landslide
				}
			case "tsunami":
				if riskData.Tsunami != nil {
					result[meshCode].Tsunami = riskData.Tsunami
				}
			}
		}

		fmt.Printf("Merged %s data (%d meshes)\n", dataType, len(data))
	}

	if err := writeJSON(*output, result); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully merged data to %s (%d total meshes)\n", *output, len(result))
}

// handleSample はサンプルデータを生成する
func handleSample() {
	fs := flag.NewFlagSet("sample", flag.ExitOnError)
	output := fs.String("output", "", "Output JSON file path")

	if err := fs.Parse(os.Args[2:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error parsing flags: %v\n", err)
		os.Exit(1)
	}

	if *output == "" {
		fmt.Fprintln(os.Stderr, "--output is required")
		fs.PrintDefaults()
		os.Exit(1)
	}

	// 東京周辺のサンプルデータを生成
	// メッシュコードは緯度経度から計算（JIS X 0410準拠）
	sampleData := map[string]*model.MeshRiskData{
		// 江東区豊洲付近（液状化高リスク）- APIジオコーディング結果: 35.661812, 139.792038
		"53393693": {
			MeshCode: "53393693",
			Earthquake: &model.EarthquakeRiskInfo{
				Level:         model.RiskLevelMedium,
				SI6Prob30Year: 26.5,
				Description:   "30年以内に震度6弱以上の確率: 26.5%",
			},
			Liquefaction: &model.LiquefactionRisk{
				Level:       model.RiskLevelHigh,
				PLValue:     18.5,
				Description: "液状化の可能性が高い",
			},
			Flood: &model.FloodRisk{
				Level:       model.RiskLevelHigh,
				DepthMax:    3.5,
				Description: "浸水想定: 3.5m未満",
			},
			Landslide: &model.LandslideRisk{
				Level:         model.RiskLevelLow,
				InWarningArea: false,
				InSpecialArea: false,
				Description:   "警戒区域外",
			},
			Tsunami: &model.TsunamiRisk{
				Level:       model.RiskLevelMedium,
				DepthMax:    1.5,
				Description: "津波浸水想定: 1.5m未満",
			},
		},
		// 東京駅付近
		"53394611": {
			MeshCode: "53394611",
			Earthquake: &model.EarthquakeRiskInfo{
				Level:         model.RiskLevelMedium,
				SI6Prob30Year: 25.0,
				Description:   "30年以内に震度6弱以上の確率: 25.0%",
			},
			Liquefaction: &model.LiquefactionRisk{
				Level:       model.RiskLevelMedium,
				PLValue:     10.0,
				Description: "液状化の可能性がある",
			},
			Flood: &model.FloodRisk{
				Level:       model.RiskLevelLow,
				DepthMax:    0.3,
				Description: "浸水想定: 0.3m未満",
			},
			Landslide: &model.LandslideRisk{
				Level:         model.RiskLevelLow,
				InWarningArea: false,
				InSpecialArea: false,
				Description:   "警戒区域外",
			},
			Tsunami: &model.TsunamiRisk{
				Level:       model.RiskLevelLow,
				DepthMax:    0.2,
				Description: "津波浸水想定: 0.2m未満",
			},
		},
		// 渋谷駅付近 - 35.658, 139.701
		"53393586": {
			MeshCode: "53393586",
			Earthquake: &model.EarthquakeRiskInfo{
				Level:         model.RiskLevelMedium,
				SI6Prob30Year: 20.0,
				Description:   "30年以内に震度6弱以上の確率: 20.0%",
			},
			Liquefaction: &model.LiquefactionRisk{
				Level:       model.RiskLevelLow,
				PLValue:     3.0,
				Description: "液状化の可能性は低い",
			},
			Flood: &model.FloodRisk{
				Level:       model.RiskLevelMedium,
				DepthMax:    1.0,
				Description: "浸水想定: 1.0m未満",
			},
			Landslide: &model.LandslideRisk{
				Level:         model.RiskLevelLow,
				InWarningArea: false,
				InSpecialArea: false,
				Description:   "警戒区域外",
			},
			Tsunami: &model.TsunamiRisk{
				Level:       model.RiskLevelNone,
				DepthMax:    0,
				Description: "津波浸水想定区域外",
			},
		},
		// 世田谷区（土砂災害リスクあり）- 35.646, 139.653
		"53393572": {
			MeshCode: "53393572",
			Earthquake: &model.EarthquakeRiskInfo{
				Level:         model.RiskLevelMedium,
				SI6Prob30Year: 18.0,
				Description:   "30年以内に震度6弱以上の確率: 18.0%",
			},
			Liquefaction: &model.LiquefactionRisk{
				Level:       model.RiskLevelLow,
				PLValue:     2.0,
				Description: "液状化の可能性は低い",
			},
			Flood: &model.FloodRisk{
				Level:       model.RiskLevelLow,
				DepthMax:    0.4,
				Description: "浸水想定: 0.4m未満",
			},
			Landslide: &model.LandslideRisk{
				Level:         model.RiskLevelMedium,
				InWarningArea: true,
				InSpecialArea: false,
				Description:   "土砂災害警戒区域内",
			},
			Tsunami: &model.TsunamiRisk{
				Level:       model.RiskLevelNone,
				DepthMax:    0,
				Description: "津波浸水想定区域外",
			},
		},
		// 大阪駅付近 - 34.7024, 135.4959
		"52350349": {
			MeshCode: "52350349",
			Earthquake: &model.EarthquakeRiskInfo{
				Level:         model.RiskLevelHigh,
				SI6Prob30Year: 32.0,
				Description:   "30年以内に震度6弱以上の確率: 32.0%",
			},
			Liquefaction: &model.LiquefactionRisk{
				Level:       model.RiskLevelMedium,
				PLValue:     8.0,
				Description: "液状化の可能性がある",
			},
			Flood: &model.FloodRisk{
				Level:       model.RiskLevelMedium,
				DepthMax:    2.0,
				Description: "浸水想定: 2.0m未満",
			},
			Landslide: &model.LandslideRisk{
				Level:         model.RiskLevelLow,
				InWarningArea: false,
				InSpecialArea: false,
				Description:   "警戒区域外",
			},
			Tsunami: &model.TsunamiRisk{
				Level:       model.RiskLevelMedium,
				DepthMax:    1.0,
				Description: "津波浸水想定: 1.0m未満",
			},
		},
	}

	if err := writeJSON(*output, sampleData); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Successfully generated sample data to %s (%d meshes)\n", *output, len(sampleData))
}

// loadJSON はJSONファイルを読み込む
func loadJSON(path string) (map[string]*model.MeshRiskData, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var result map[string]*model.MeshRiskData
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return result, nil
}

// writeJSON はJSONファイルを書き込む
func writeJSON(path string, data interface{}) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}

	if err := os.WriteFile(path, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
