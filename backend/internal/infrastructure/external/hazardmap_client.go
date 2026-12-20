package external

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"time"
)

const (
	defaultHazardmapRateLimit = 5 // requests per second
	defaultHazardmapTimeout   = 10 * time.Second
)

// HazardmapType represents the type of hazard map
type HazardmapType string

const (
	HazardmapTypeFlood     HazardmapType = "flood"
	HazardmapTypeTsunami   HazardmapType = "tsunami"
	HazardmapTypeLandslide HazardmapType = "landslide"
)

// Hazardmap tile URLs from disaportaldata.gsi.go.jp
var hazardmapTileURLs = map[HazardmapType]string{
	HazardmapTypeFlood:     "https://disaportaldata.gsi.go.jp/raster/01_flood_l2_shinsuishin_data/{z}/{x}/{y}.png",
	HazardmapTypeTsunami:   "https://disaportaldata.gsi.go.jp/raster/04_tsunami_newlegend_data/{z}/{x}/{y}.png",
	HazardmapTypeLandslide: "https://disaportaldata.gsi.go.jp/raster/05_dosekiryukeikaikuiki/{z}/{x}/{y}.png",
}

// HazardmapClientConfig contains configuration for the hazard map client
type HazardmapClientConfig struct {
	RateLimit int
	Timeout   time.Duration
}

// DefaultHazardmapClientConfig returns the default configuration
func DefaultHazardmapClientConfig() HazardmapClientConfig {
	return HazardmapClientConfig{
		RateLimit: defaultHazardmapRateLimit,
		Timeout:   defaultHazardmapTimeout,
	}
}

// HazardmapClientConfigFromEnv creates configuration from environment variables
func HazardmapClientConfigFromEnv() HazardmapClientConfig {
	config := DefaultHazardmapClientConfig()

	if rateLimit := os.Getenv("HAZARDMAP_RATE_LIMIT"); rateLimit != "" {
		if limit, err := strconv.Atoi(rateLimit); err == nil && limit > 0 {
			config.RateLimit = limit
		}
	}

	return config
}

// HazardmapClient handles fetching hazard map tiles
type HazardmapClient struct {
	config      HazardmapClientConfig
	httpClient  *http.Client
	rateLimiter <-chan time.Time
}

// NewHazardmapClient creates a new hazard map client
func NewHazardmapClient(config HazardmapClientConfig) *HazardmapClient {
	return &HazardmapClient{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		rateLimiter: time.Tick(time.Second / time.Duration(config.RateLimit)),
	}
}

// TileCoordinate represents a tile coordinate (z/x/y)
type TileCoordinate struct {
	Z int
	X int
	Y int
}

// GetTile fetches a hazard map tile
func (c *HazardmapClient) GetTile(ctx context.Context, hazardType HazardmapType, coord TileCoordinate) ([]byte, error) {
	<-c.rateLimiter

	urlTemplate, ok := hazardmapTileURLs[hazardType]
	if !ok {
		return nil, fmt.Errorf("unknown hazard type: %s", hazardType)
	}

	url := replaceURLPlaceholders(urlTemplate, coord)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return body, nil
}

func replaceURLPlaceholders(url string, coord TileCoordinate) string {
	url = replaceAll(url, "{z}", strconv.Itoa(coord.Z))
	url = replaceAll(url, "{x}", strconv.Itoa(coord.X))
	url = replaceAll(url, "{y}", strconv.Itoa(coord.Y))
	return url
}

func replaceAll(s, old, new string) string {
	result := ""
	for i := 0; i < len(s); {
		if i+len(old) <= len(s) && s[i:i+len(old)] == old {
			result += new
			i += len(old)
		} else {
			result += string(s[i])
			i++
		}
	}
	return result
}

// LatLngToTile converts latitude/longitude to tile coordinates
func LatLngToTile(lat, lng float64, zoom int) TileCoordinate {
	n := math.Pow(2, float64(zoom))
	x := int((lng + 180.0) / 360.0 * n)

	latRad := lat * math.Pi / 180.0
	y := int((1.0 - math.Log(math.Tan(latRad)+1.0/math.Cos(latRad))/math.Pi) / 2.0 * n)

	return TileCoordinate{
		Z: zoom,
		X: x,
		Y: y,
	}
}
