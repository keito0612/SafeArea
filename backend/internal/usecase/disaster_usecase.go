//go:generate mockgen -source=$GOFILE -destination=../mock/mock_disaster_usecase.go -package=mock

package usecase

import (
	"context"

	"github.com/isobekeito/safearea/internal/domain/model"
	"github.com/isobekeito/safearea/internal/dto/response"
)

// DisasterUseCase は災害データ操作のユースケースインターフェース
type DisasterUseCase interface {
	// GetDisasterHistory は住所から災害履歴を取得する
	GetDisasterHistory(ctx context.Context, address string) (*response.DisasterHistoryResponse, error)

	// CreateDisasterWithAreas は災害とその被災地域を作成する
	CreateDisasterWithAreas(ctx context.Context, disaster *model.Disaster, areas []*model.DisasterArea) error
}
