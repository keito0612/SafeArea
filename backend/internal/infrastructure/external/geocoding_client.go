package external

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"app/internal/domain/repository"
)

const (
	defaultGeocodingURL = "https://msearch.gsi.go.jp/address-search/AddressSearch"
	geocodingTimeout    = 5 * time.Second
	maxRetries          = 1
)

type geocodingResponse struct {
	Geometry struct {
		Coordinates []float64 `json:"coordinates"`
	} `json:"geometry"`
	Properties struct {
		AddressCode string `json:"addressCode"`
	} `json:"properties"`
}

type geocodingClientImpl struct {
	baseURL    string
	httpClient *http.Client
}

func NewGeocodingClient() repository.GeocodingClient {
	return &geocodingClientImpl{
		baseURL: defaultGeocodingURL,
		httpClient: &http.Client{
			Timeout: geocodingTimeout,
		},
	}
}

func NewGeocodingClientWithURL(baseURL string) repository.GeocodingClient {
	return &geocodingClientImpl{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: geocodingTimeout,
		},
	}
}

func (c *geocodingClientImpl) Geocode(ctx context.Context, address string) (*repository.GeocodingResult, error) {
	var lastErr error

	for i := 0; i <= maxRetries; i++ {
		result, err := c.doGeocode(ctx, address)
		if err == nil {
			return result, nil
		}
		lastErr = err

		if ctx.Err() != nil {
			return nil, fmt.Errorf("geocoding cancelled: %w", ctx.Err())
		}

		if i < maxRetries {
			time.Sleep(100 * time.Millisecond)
		}
	}

	return nil, fmt.Errorf("geocoding failed after retries: %w", lastErr)
}

func (c *geocodingClientImpl) doGeocode(ctx context.Context, address string) (*repository.GeocodingResult, error) {
	reqURL := fmt.Sprintf("%s?q=%s", c.baseURL, url.QueryEscape(address))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var results []geocodingResponse
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no results found for address: %s", address)
	}

	first := results[0]
	if len(first.Geometry.Coordinates) < 2 {
		return nil, fmt.Errorf("invalid coordinates in response")
	}

	return &repository.GeocodingResult{
		Coordinates: repository.Coordinates{
			Lng: first.Geometry.Coordinates[0],
			Lat: first.Geometry.Coordinates[1],
		},
		AddressCode: first.Properties.AddressCode,
	}, nil
}
