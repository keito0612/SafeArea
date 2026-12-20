package usecase

import (
	"context"

	domainmodel "app/internal/domain/model"
	"app/internal/domain/repository"
	"app/internal/dto/response"
	"app/internal/util"
)

type disasterUseCaseImpl struct {
	geocodingClient repository.GeocodingClient
	disasterRepo    repository.DisasterRepository
}

func NewDisasterUseCase(
	geocodingClient repository.GeocodingClient,
	disasterRepo repository.DisasterRepository,
) DisasterUseCase {
	return &disasterUseCaseImpl{
		geocodingClient: geocodingClient,
		disasterRepo:    disasterRepo,
	}
}

func (u *disasterUseCaseImpl) GetDisasterHistory(ctx context.Context, address string) (*response.DisasterHistoryResponse, error) {
	geocodeResult, err := u.geocodingClient.Geocode(ctx, address)
	if err != nil {
		return nil, err
	}

	// まずaddressCodeから都道府県コードを取得
	prefCode := util.ExtractPrefectureCode(geocodeResult.AddressCode)
	// addressCodeが空の場合は住所文字列から抽出
	if prefCode == "" {
		prefCode = util.ExtractPrefectureCodeFromAddress(address)
	}
	if prefCode == "" {
		return &response.DisasterHistoryResponse{
			Disasters: []response.DisasterItem{},
		}, nil
	}

	// 都道府県テーブルからIDを取得してリレーションで検索
	pref, err := u.disasterRepo.FindPrefectureByCode(ctx, prefCode)
	if err != nil || pref == nil {
		return &response.DisasterHistoryResponse{
			Disasters: []response.DisasterItem{},
		}, nil
	}

	disasterList, err := u.disasterRepo.FindByPrefectureID(ctx, pref.ID)
	if err != nil {
		return nil, err
	}

	return &response.DisasterHistoryResponse{
		Disasters: u.convertToDisasterItems(disasterList),
	}, nil
}

func (u *disasterUseCaseImpl) convertToDisasterItems(disasters []domainmodel.Disaster) []response.DisasterItem {
	items := make([]response.DisasterItem, len(disasters))
	for i, d := range disasters {
		damage := ""
		if d.Damage != nil {
			damage = *d.Damage
		}
		items[i] = response.DisasterItem{
			ID:     d.ID,
			Type:   string(d.Type),
			Name:   d.Name,
			Year:   d.Year,
			Damage: damage,
		}
	}
	return items
}
