package usecase

import (
	"context"

	"app/internal/domain/model"
	"app/internal/domain/repository"
	"app/internal/dto/response"
	"app/internal/util"
)

type searchUseCaseImpl struct {
	geocodingClient  repository.GeocodingClient
	riskDataProvider repository.RiskDataProvider
	disasterRepo     repository.DisasterRepository
}

func NewSearchUseCase(
	geocodingClient repository.GeocodingClient,
	riskDataProvider repository.RiskDataProvider,
	disasterRepo repository.DisasterRepository,
) SearchUseCase {
	return &searchUseCaseImpl{
		geocodingClient:  geocodingClient,
		riskDataProvider: riskDataProvider,
		disasterRepo:     disasterRepo,
	}
}

func (u *searchUseCaseImpl) Search(ctx context.Context, address string) (*response.SearchResponse, error) {
	geocodeResult, err := u.geocodingClient.Geocode(ctx, address)
	if err != nil {
		return nil, err
	}

	riskData, err := u.riskDataProvider.FindByLatLng(ctx, geocodeResult.Coordinates.Lat, geocodeResult.Coordinates.Lng)
	if err != nil {
		return nil, err
	}

	resp := u.buildSearchResponse(address, geocodeResult, riskData)

	// まずaddressCodeから都道府県コードを取得
	prefCode := util.ExtractPrefectureCode(geocodeResult.AddressCode)
	// addressCodeが空の場合は住所文字列から抽出
	if prefCode == "" {
		prefCode = util.ExtractPrefectureCodeFromAddress(address)
	}
	if prefCode != "" {
		// 都道府県テーブルからIDを取得してリレーションで検索
		pref, err := u.disasterRepo.FindPrefectureByCode(ctx, prefCode)
		if err == nil && pref != nil {
			count, err := u.disasterRepo.CountByPrefectureID(ctx, pref.ID)
			if err == nil {
				resp.DisasterHistoryCount = count
			}
		}
	}

	return resp, nil
}

func (u *searchUseCaseImpl) buildSearchResponse(address string, geocode *repository.GeocodingResult, riskData *model.MeshRiskData) *response.SearchResponse {
	resp := &response.SearchResponse{
		Address: address,
		Coordinates: response.Coordinates{
			Lat: geocode.Coordinates.Lat,
			Lng: geocode.Coordinates.Lng,
		},
		OverallRisk: string(model.RiskLevelUnknown),
		Risks:       []response.RiskItem{},
		Tags:        []string{},
	}

	if riskData == nil {
		return resp
	}

	resp.OverallRisk = string(riskData.CalculateOverallRisk())

	if riskData.Earthquake != nil {
		resp.Risks = append(resp.Risks, response.RiskItem{
			Type:        string(model.RiskTypeEarthquake),
			Level:       string(riskData.Earthquake.Level),
			Description: riskData.Earthquake.Description,
		})
	}
	if riskData.Liquefaction != nil {
		resp.Risks = append(resp.Risks, response.RiskItem{
			Type:        string(model.RiskTypeLiquefaction),
			Level:       string(riskData.Liquefaction.Level),
			Description: riskData.Liquefaction.Description,
		})
	}
	if riskData.Flood != nil {
		resp.Risks = append(resp.Risks, response.RiskItem{
			Type:        string(model.RiskTypeFlood),
			Level:       string(riskData.Flood.Level),
			Description: riskData.Flood.Description,
		})
	}
	if riskData.Landslide != nil {
		resp.Risks = append(resp.Risks, response.RiskItem{
			Type:        string(model.RiskTypeLandslide),
			Level:       string(riskData.Landslide.Level),
			Description: riskData.Landslide.Description,
		})
	}
	if riskData.Tsunami != nil {
		resp.Risks = append(resp.Risks, response.RiskItem{
			Type:        string(model.RiskTypeTsunami),
			Level:       string(riskData.Tsunami.Level),
			Description: riskData.Tsunami.Description,
		})
	}

	highRiskTypes := riskData.GetHighRiskTypes()
	for _, rt := range highRiskTypes {
		resp.Tags = append(resp.Tags, string(rt))
	}

	return resp
}
