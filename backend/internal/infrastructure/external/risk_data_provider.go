package external

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"app/internal/domain/model"
	"app/internal/domain/repository"
	"app/internal/util"
)

type RiskDataProviderConfig struct {
	Source    string
	LocalPath string
	S3Bucket  string
	S3Key     string
}

type riskDataProviderImpl struct {
	config  RiskDataProviderConfig
	data    map[string]*model.MeshRiskData
	loaded  bool
	loadErr error
	mu      sync.RWMutex
}

func NewRiskDataProvider(cfg RiskDataProviderConfig) repository.RiskDataProvider {
	return &riskDataProviderImpl{
		config: cfg,
		data:   make(map[string]*model.MeshRiskData),
	}
}

func NewRiskDataProviderFromEnv() repository.RiskDataProvider {
	source := os.Getenv("RISK_DATA_SOURCE")
	if source == "" {
		source = "local"
	}

	localPath := os.Getenv("RISK_DATA_LOCAL_PATH")
	if localPath == "" {
		localPath = "data/risk_data.json"
	}

	return NewRiskDataProvider(RiskDataProviderConfig{
		Source:    source,
		LocalPath: localPath,
		S3Bucket:  os.Getenv("RISK_DATA_S3_BUCKET"),
		S3Key:     os.Getenv("RISK_DATA_S3_KEY"),
	})
}

func (r *riskDataProviderImpl) FindByMeshCode(ctx context.Context, meshCode string) (*model.MeshRiskData, error) {
	if err := r.ensureLoaded(ctx); err != nil {
		return nil, fmt.Errorf("failed to load risk data: %w", err)
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	data, ok := r.data[meshCode]
	if !ok {
		return nil, nil
	}

	return data, nil
}

func (r *riskDataProviderImpl) FindByLatLng(ctx context.Context, lat, lng float64) (*model.MeshRiskData, error) {
	meshCode := util.LatLngToMeshCode(lat, lng)
	return r.FindByMeshCode(ctx, meshCode)
}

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

	if r.loaded {
		return r.loadErr
	}

	err := r.loadData(ctx)
	r.loaded = true
	r.loadErr = err
	return err
}

func (r *riskDataProviderImpl) loadData(ctx context.Context) error {
	var data []byte
	var err error

	switch r.config.Source {
	case "local":
		data, err = os.ReadFile(r.config.LocalPath)
		if err != nil {
			return fmt.Errorf("failed to read local file: %w", err)
		}
	case "s3":
		return fmt.Errorf("S3 source not implemented yet")
	default:
		return fmt.Errorf("unknown source: %s", r.config.Source)
	}

	var riskData map[string]*model.MeshRiskData
	if err := json.Unmarshal(data, &riskData); err != nil {
		return fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	r.data = riskData
	return nil
}
