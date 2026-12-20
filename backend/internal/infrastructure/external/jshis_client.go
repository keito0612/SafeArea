package external

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"

	"app/internal/dto/external"
)

const (
	defaultJSHISBaseURL   = "https://www.j-shis.bosai.go.jp/map/api/pshm"
	defaultJSHISRateLimit = 1 // requests per second
	defaultJSHISTimeout   = 30 * time.Second
)

// JSHISClientConfig contains configuration for the J-SHIS client
type JSHISClientConfig struct {
	BaseURL   string
	RateLimit int
	Timeout   time.Duration
}

// DefaultJSHISClientConfig returns the default configuration
func DefaultJSHISClientConfig() JSHISClientConfig {
	return JSHISClientConfig{
		BaseURL:   defaultJSHISBaseURL,
		RateLimit: defaultJSHISRateLimit,
		Timeout:   defaultJSHISTimeout,
	}
}

// JSHISClientConfigFromEnv creates configuration from environment variables
func JSHISClientConfigFromEnv() JSHISClientConfig {
	config := DefaultJSHISClientConfig()

	if baseURL := os.Getenv("JSHIS_BASE_URL"); baseURL != "" {
		config.BaseURL = baseURL
	}

	if rateLimit := os.Getenv("JSHIS_RATE_LIMIT"); rateLimit != "" {
		if limit, err := strconv.Atoi(rateLimit); err == nil && limit > 0 {
			config.RateLimit = limit
		}
	}

	return config
}

// JSHISClient handles communication with the J-SHIS API
type JSHISClient struct {
	config      JSHISClientConfig
	httpClient  *http.Client
	rateLimiter <-chan time.Time
}

// NewJSHISClient creates a new J-SHIS client
func NewJSHISClient(config JSHISClientConfig) *JSHISClient {
	return &JSHISClient{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		rateLimiter: time.Tick(time.Second / time.Duration(config.RateLimit)),
	}
}

// GetMeshInfo fetches seismic risk data for a specific mesh area
// year: target year (e.g., "Y2024")
// meshCode: 3rd level mesh code
func (c *JSHISClient) GetMeshInfo(ctx context.Context, year string, meshCode string) (*external.JSHISMeshInfo, error) {
	<-c.rateLimiter

	// URL format: /Y2024/AVR/TTL_MTTL/meshinfo.geojson?mesh={meshCode}&epsg=4326
	// epsg=4326 is WGS84 coordinate system
	url := fmt.Sprintf("%s/%s/AVR/TTL_MTTL/meshinfo.geojson?mesh=%s&epsg=4326", c.config.BaseURL, year, meshCode)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result external.JSHISMeshInfo
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// GetMeshInfoByPosition fetches seismic risk data for a specific location
// lat, lng: coordinates
func (c *JSHISClient) GetMeshInfoByPosition(ctx context.Context, year string, lat, lng float64) (*external.JSHISMeshInfo, error) {
	<-c.rateLimiter

	// URL format: /Y2024/AVR/TTL_MTTL/meshinfo.geojson?position={lng},{lat}&epsg=4326
	// epsg=4326 is WGS84 coordinate system
	url := fmt.Sprintf("%s/%s/AVR/TTL_MTTL/meshinfo.geojson?position=%.6f,%.6f&epsg=4326", c.config.BaseURL, year, lng, lat)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result external.JSHISMeshInfo
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}

// LiquefactionRiskLevel estimates liquefaction risk from AVS30 value
// AVS30 < 180 m/s: High risk
// AVS30 180-300 m/s: Medium risk
// AVS30 > 300 m/s: Low risk
func LiquefactionRiskFromAVS30(avs30 float64) string {
	if avs30 <= 0 {
		return "unknown"
	}
	if avs30 < 180 {
		return "high"
	}
	if avs30 < 300 {
		return "medium"
	}
	return "low"
}
