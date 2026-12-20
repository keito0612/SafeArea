package usecase

import (
	"context"

	"app/internal/dto/response"
)

type SearchUseCase interface {
	Search(ctx context.Context, address string) (*response.SearchResponse, error)
}
