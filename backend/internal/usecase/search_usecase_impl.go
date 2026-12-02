package usecase

import (
	"context"
	"fmt"

	"github.com/isobekeito/safearea/internal/domain/model"
	"github.com/isobekeito/safearea/internal/domain/repository"
	"github.com/isobekeito/safearea/internal/dto/response"
	"github.com/isobekeito/safearea/internal/infrastructure/external"
	"github.com/isobekeito/safearea/internal/util"
)

// searchUseCaseImpl はSearchUseCaseの実装
type searchUseCaseImpl struct {
	geocodingClient  external.GeocodingClient
	disasterRepo     repository.DisasterRepository
	riskDataProvider external.RiskDataProvider
}

// NewSearchUseCase はSearchUseCaseの新しいインスタンスを作成する
func NewSearchUseCase(
	geocodingClient external.GeocodingClient,
	disasterRepo repository.DisasterRepository,
	riskDataProvider external.RiskDataProvider,
) SearchUseCase {
	return &searchUseCaseImpl{
		geocodingClient:  geocodingClient,
		disasterRepo:     disasterRepo,
		riskDataProvider: riskDataProvider,
	}
}

// Search は住所から災害リスクを検索する
func (u *searchUseCaseImpl) Search(ctx context.Context, address string) (*response.SearchResponse, error) {
	// 1. ジオコーディング（住所→緯度経度）
	geocodeResult, err := u.geocodingClient.Geocode(ctx, address)
	if err != nil {
		return nil, fmt.Errorf("failed to geocode address: %w", err)
	}

	// 2. 住所から都道府県・市区町村を抽出
	addrInfo := util.ParseAddress(address)

	// 3. 災害履歴件数を取得
	var disasterCount int
	if addrInfo.PrefectureCode != "" {
		if addrInfo.City != "" {
			disasterModels, err := u.disasterRepo.FindByCity(ctx, addrInfo.PrefectureCode, addrInfo.City)
			if err == nil {
				disasterCount = len(disasterModels)
			}
		} else {
			disasterModels, err := u.disasterRepo.FindByPrefecture(ctx, addrInfo.PrefectureCode)
			if err == nil {
				disasterCount = len(disasterModels)
			}
		}
	}

	// 4. リスクデータを取得
	var risks []response.RiskItem
	var tags []string
	overallRisk := "unknown"

	riskData, err := u.riskDataProvider.FindByLatLng(ctx, geocodeResult.Coordinates.Lat, geocodeResult.Coordinates.Lng)
	if err != nil {
		// リスクデータ取得に失敗してもエラーにはしない（ログ出力のみ）
		// TODO: ログ出力を追加
	} else if riskData != nil {
		risks = buildRisks(riskData)
		tags = buildTags(riskData)
		overallRisk = string(riskData.CalculateOverallRisk())
	}

	return &response.SearchResponse{
		Address: address,
		Coordinates: response.Coordinates{
			Lat: geocodeResult.Coordinates.Lat,
			Lng: geocodeResult.Coordinates.Lng,
		},
		OverallRisk:          overallRisk,
		Risks:                risks,
		Tags:                 tags,
		DisasterHistoryCount: disasterCount,
	}, nil
}

// buildRisks はリスクデータからRiskItemのスライスを構築する
func buildRisks(data *model.MeshRiskData) []response.RiskItem {
	var risks []response.RiskItem

	if data.Earthquake != nil {
		risks = append(risks, response.RiskItem{
			Type:        string(model.RiskTypeEarthquake),
			Level:       string(data.Earthquake.Level),
			Description: data.Earthquake.Description,
		})
	}

	if data.Liquefaction != nil {
		risks = append(risks, response.RiskItem{
			Type:        string(model.RiskTypeLiquefaction),
			Level:       string(data.Liquefaction.Level),
			Description: data.Liquefaction.Description,
		})
	}

	if data.Flood != nil {
		risks = append(risks, response.RiskItem{
			Type:        string(model.RiskTypeFlood),
			Level:       string(data.Flood.Level),
			Description: data.Flood.Description,
		})
	}

	if data.Landslide != nil {
		risks = append(risks, response.RiskItem{
			Type:        string(model.RiskTypeLandslide),
			Level:       string(data.Landslide.Level),
			Description: data.Landslide.Description,
		})
	}

	if data.Tsunami != nil {
		risks = append(risks, response.RiskItem{
			Type:        string(model.RiskTypeTsunami),
			Level:       string(data.Tsunami.Level),
			Description: data.Tsunami.Description,
		})
	}

	return risks
}

// buildTags は高リスクのタグを構築する（highまたはmediumのリスク種別）
func buildTags(data *model.MeshRiskData) []string {
	highRiskTypes := data.GetHighRiskTypes()
	tags := make([]string, len(highRiskTypes))
	for i, t := range highRiskTypes {
		tags[i] = string(t)
	}
	return tags
}
