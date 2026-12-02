package external

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"golang.org/x/time/rate"

	dto "github.com/isobekeito/safearea/internal/dto/external"
)

const (
	// 防災科研 災害事例データベース ArcGIS REST API
	// 提供元: 国立研究開発法人 防災科学技術研究所（NIED）
	// API仕様: https://dstr.mhr.bosai.go.jp/dedb/API.html
	defaultBosaiBaseURL = "https://agis.bosai.go.jp/webgis/rest/services/dil-db/saigai/MapServer/0/query"
	bosaiTimeout        = 30 * time.Second
	bosaiMaxRetries     = 3
	bosaiInitialBackoff = 1 * time.Second
)

// BosaiClient は防災科研災害事例データベースAPIのクライアントインターフェース
type BosaiClient interface {
	// FetchDisasters は災害データを取得する
	FetchDisasters(ctx context.Context, offset, limit int) (*dto.BosaiDisasterResponse, error)
}

// bosaiClientImpl はBosaiClientの実装
type bosaiClientImpl struct {
	baseURL    string
	httpClient *http.Client
	limiter    *rate.Limiter
}

// BosaiClientOption はBosaiClientのオプション
type BosaiClientOption func(*bosaiClientImpl)

// WithBaseURL はベースURLを設定する
func WithBaseURL(url string) BosaiClientOption {
	return func(c *bosaiClientImpl) {
		c.baseURL = url
	}
}

// WithHTTPClient はHTTPクライアントを設定する
func WithHTTPClient(client *http.Client) BosaiClientOption {
	return func(c *bosaiClientImpl) {
		c.httpClient = client
	}
}

// WithRateLimiter はレートリミッターを設定する
func WithRateLimiter(limiter *rate.Limiter) BosaiClientOption {
	return func(c *bosaiClientImpl) {
		c.limiter = limiter
	}
}

// NewBosaiClient はBosaiClientの新しいインスタンスを作成する
func NewBosaiClient(opts ...BosaiClientOption) BosaiClient {
	c := &bosaiClientImpl{
		baseURL: defaultBosaiBaseURL,
		httpClient: &http.Client{
			Timeout: bosaiTimeout,
		},
		// 2 requests per second
		limiter: rate.NewLimiter(rate.Limit(2), 1),
	}

	for _, opt := range opts {
		opt(c)
	}

	return c
}

// FetchDisasters は災害データを取得する
func (c *bosaiClientImpl) FetchDisasters(ctx context.Context, offset, limit int) (*dto.BosaiDisasterResponse, error) {
	// レートリミットを適用
	if err := c.limiter.Wait(ctx); err != nil {
		return nil, fmt.Errorf("rate limit wait failed: %w", err)
	}

	// URLを構築
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse base URL: %w", err)
	}

	q := u.Query()
	q.Set("where", "1=1")
	q.Set("outFields", "OBJECTID,SAIGAI_MEISYO,SAIGAI_SYURUI,SAIGAI_YEAR,BASHO_KEN,BASHO_SHI,CHIDAN_CODE")
	q.Set("f", "json")
	q.Set("resultOffset", strconv.Itoa(offset))
	q.Set("resultRecordCount", strconv.Itoa(limit))
	u.RawQuery = q.Encode()

	// リトライ付きでリクエスト
	var lastErr error
	backoff := bosaiInitialBackoff

	for attempt := 0; attempt < bosaiMaxRetries; attempt++ {
		if attempt > 0 {
			slog.Info("retrying request", "attempt", attempt+1, "backoff", backoff)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
			backoff *= 2
		}

		resp, err := c.doRequest(ctx, u.String())
		if err != nil {
			lastErr = err
			slog.Warn("request failed", "attempt", attempt+1, "error", err)
			continue
		}

		return resp, nil
	}

	return nil, fmt.Errorf("all retries failed: %w", lastErr)
}

// doRequest は実際のHTTPリクエストを実行する
func (c *bosaiClientImpl) doRequest(ctx context.Context, url string) (*dto.BosaiDisasterResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var result dto.BosaiDisasterResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &result, nil
}
