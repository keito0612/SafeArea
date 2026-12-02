//go:generate mockgen -source=$GOFILE -destination=../../mock/mock_risk_data_provider.go -package=mock

package external

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/isobekeito/safearea/internal/domain/model"
	"github.com/isobekeito/safearea/internal/infrastructure/storage"
	"github.com/isobekeito/safearea/internal/util"
)

// RiskDataProvider はリスクデータへのアクセスを提供するインターフェース
type RiskDataProvider interface {
	// FindByMeshCode はメッシュコードでリスクデータを検索する
	FindByMeshCode(ctx context.Context, meshCode string) (*model.MeshRiskData, error)

	// FindByLatLng は緯度経度でリスクデータを検索する
	// 内部でメッシュコードに変換して検索を行う
	FindByLatLng(ctx context.Context, lat, lng float64) (*model.MeshRiskData, error)
}

// RiskDataProviderConfig はリスクデータプロバイダーの設定
type RiskDataProviderConfig struct {
	FileKey string // ファイルキー（例: "risk_data.json"）
}

// riskDataProviderImpl はRiskDataProviderの実装
type riskDataProviderImpl struct {
	storage storage.FileStorage
	config  RiskDataProviderConfig
	data    map[string]*model.MeshRiskData
	loaded  bool
	loadErr error
	mu      sync.RWMutex
}

// NewRiskDataProvider はRiskDataProviderの新しいインスタンスを作成する
func NewRiskDataProvider(fileStorage storage.FileStorage, cfg RiskDataProviderConfig) RiskDataProvider {
	return &riskDataProviderImpl{
		storage: fileStorage,
		config:  cfg,
		data:    make(map[string]*model.MeshRiskData),
	}
}

// FindByMeshCode はメッシュコードでリスクデータを検索する
func (r *riskDataProviderImpl) FindByMeshCode(ctx context.Context, meshCode string) (*model.MeshRiskData, error) {
	if err := r.ensureLoaded(ctx); err != nil {
		return nil, fmt.Errorf("failed to load risk data: %w", err)
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	data, ok := r.data[meshCode]
	if !ok {
		// データがない場合はnilを返す（エラーではない）
		return nil, nil
	}

	return data, nil
}

// FindByLatLng は緯度経度でリスクデータを検索する
func (r *riskDataProviderImpl) FindByLatLng(ctx context.Context, lat, lng float64) (*model.MeshRiskData, error) {
	meshCode := util.LatLngToMeshCode(lat, lng)
	return r.FindByMeshCode(ctx, meshCode)
}

// ensureLoaded はデータがロードされていることを保証する
func (r *riskDataProviderImpl) ensureLoaded(ctx context.Context) error {
	r.mu.RLock()
	if r.loaded {
		err := r.loadErr
		r.mu.RUnlock()
		return err
	}
	r.mu.RUnlock()

	r.mu.Lock()
	defer r.mu.Unlock()

	// ダブルチェック
	if r.loaded {
		return r.loadErr
	}

	err := r.loadData(ctx)
	r.loaded = true
	r.loadErr = err
	return err
}

// loadData はFileStorageからデータをロードする
func (r *riskDataProviderImpl) loadData(ctx context.Context) error {
	data, err := r.storage.Get(ctx, r.config.FileKey)
	if err != nil {
		return fmt.Errorf("failed to get risk data file: %w", err)
	}

	var riskData map[string]*model.MeshRiskData
	if err := json.Unmarshal(data, &riskData); err != nil {
		return fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	r.data = riskData
	return nil
}

// Reload はデータを強制的に再ロードする
func (r *riskDataProviderImpl) Reload(ctx context.Context) error {
	r.mu.Lock()
	r.loaded = false
	r.loadErr = nil
	r.mu.Unlock()

	return r.ensureLoaded(ctx)
}

// GetLoadedCount はロードされたメッシュ数を返す
func (r *riskDataProviderImpl) GetLoadedCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.data)
}
