package usecase

import (
	"context"

	"app/internal/dto/response"
)

type DisasterUseCase interface {
	GetDisasterHistory(ctx context.Context, address string) (*response.DisasterHistoryResponse, error)
}
