package repository

import (
	"context"

	"app/internal/domain/model"
)

type DisasterRepository interface {
	FindByPrefectureID(ctx context.Context, prefID int64) ([]model.Disaster, error)
	CountByPrefectureID(ctx context.Context, prefID int64) (int, error)
	FindPrefectureByCode(ctx context.Context, code string) (*model.Prefecture, error)
}
