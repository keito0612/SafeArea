package repository

import (
	"context"

	"app/internal/domain/model"
)

type RiskDataProvider interface {
	FindByMeshCode(ctx context.Context, meshCode string) (*model.MeshRiskData, error)
	FindByLatLng(ctx context.Context, lat, lng float64) (*model.MeshRiskData, error)
}
