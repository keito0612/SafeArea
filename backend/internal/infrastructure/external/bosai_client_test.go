package external

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"

	dto "github.com/isobekeito/safearea/internal/dto/external"
)

func TestBosaiClient_FetchDisasters_Success(t *testing.T) {
	// Arrange
	mockResponse := dto.BosaiDisasterResponse{
		Features: []dto.BosaiFeature{
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     1,
					DisasterName: "東日本大震災",
					DisasterType: dto.BosaiDisasterTypeEarthquake,
					Year:         2011,
					Prefecture:   "宮城県",
					City:         "仙台市",
					CityCode:     "04100",
				},
			},
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     2,
					DisasterName: "令和元年東日本台風",
					DisasterType: 6, // 台風関連
					Year:         2019,
					Prefecture:   "東京都",
					City:         "世田谷区",
					CityCode:     "13112",
				},
			},
		},
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "json", r.URL.Query().Get("f"))
		assert.Equal(t, "0", r.URL.Query().Get("resultOffset"))
		assert.Equal(t, "100", r.URL.Query().Get("resultRecordCount"))

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	client := NewBosaiClient(
		WithBaseURL(server.URL),
		WithRateLimiter(rate.NewLimiter(rate.Inf, 1)),
	)

	// Act
	result, err := client.FetchDisasters(context.Background(), 0, 100)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Features, 2)
	assert.Equal(t, "東日本大震災", result.Features[0].Attributes.DisasterName)
	assert.Equal(t, dto.BosaiDisasterTypeEarthquake, result.Features[0].Attributes.DisasterType)
	assert.Equal(t, 2011, result.Features[0].Attributes.Year)
}

func TestBosaiClient_FetchDisasters_Pagination(t *testing.T) {
	// Arrange
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		offset := r.URL.Query().Get("resultOffset")
		limit := r.URL.Query().Get("resultRecordCount")

		assert.Equal(t, "1000", offset)
		assert.Equal(t, "500", limit)

		mockResponse := dto.BosaiDisasterResponse{
			Features: []dto.BosaiFeature{},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	client := NewBosaiClient(
		WithBaseURL(server.URL),
		WithRateLimiter(rate.NewLimiter(rate.Inf, 1)),
	)

	// Act
	result, err := client.FetchDisasters(context.Background(), 1000, 500)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, 1, callCount)
}

func TestBosaiClient_FetchDisasters_RetryOnError(t *testing.T) {
	// Arrange
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		mockResponse := dto.BosaiDisasterResponse{
			Features: []dto.BosaiFeature{
				{
					Attributes: dto.BosaiAttributes{
						ObjectID:     1,
						DisasterName: "テスト災害",
						DisasterType: dto.BosaiDisasterTypeEarthquake,
						Year:         2020,
						Prefecture:   "北海道",
						City:         "札幌市",
						CityCode:     "01100",
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(mockResponse)
	}))
	defer server.Close()

	client := NewBosaiClient(
		WithBaseURL(server.URL),
		WithRateLimiter(rate.NewLimiter(rate.Inf, 1)),
	)

	// Act
	result, err := client.FetchDisasters(context.Background(), 0, 100)

	// Assert
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Len(t, result.Features, 1)
	assert.Equal(t, 3, callCount)
}

func TestBosaiClient_FetchDisasters_AllRetriesFailed(t *testing.T) {
	// Arrange
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewBosaiClient(
		WithBaseURL(server.URL),
		WithRateLimiter(rate.NewLimiter(rate.Inf, 1)),
	)

	// Act
	result, err := client.FetchDisasters(context.Background(), 0, 100)

	// Assert
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "all retries failed")
	assert.Equal(t, 3, callCount)
}

func TestBosaiClient_FetchDisasters_ContextCancelled(t *testing.T) {
	// Arrange
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewBosaiClient(
		WithBaseURL(server.URL),
		WithRateLimiter(rate.NewLimiter(rate.Inf, 1)),
	)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Act
	result, err := client.FetchDisasters(ctx, 0, 100)

	// Assert
	require.Error(t, err)
	assert.Nil(t, result)
}

func TestBosaiClient_FetchDisasters_InvalidJSON(t *testing.T) {
	// Arrange
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("invalid json"))
	}))
	defer server.Close()

	client := NewBosaiClient(
		WithBaseURL(server.URL),
		WithRateLimiter(rate.NewLimiter(rate.Inf, 1)),
	)

	// Act
	result, err := client.FetchDisasters(context.Background(), 0, 100)

	// Assert
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to unmarshal response")
}
