package batch

import (
	"fmt"
	"log/slog"

	"github.com/isobekeito/safearea/internal/domain/model"
	dto "github.com/isobekeito/safearea/internal/dto/external"
	"github.com/isobekeito/safearea/internal/util"
)

// DisasterWithAreas は災害とその被災地域をまとめた構造体
type DisasterWithAreas struct {
	Disaster *model.Disaster
	Areas    []*model.DisasterArea
}

// DisasterConverter は防災科研APIのレスポンスをドメインモデルに変換する
type DisasterConverter struct{}

// NewDisasterConverter はDisasterConverterの新しいインスタンスを作成する
func NewDisasterConverter() *DisasterConverter {
	return &DisasterConverter{}
}

// Convert は防災科研APIのレスポンスをDisasterWithAreasのスライスに変換する
// 同じ災害名+年を持つレコードは1つのDisasterにまとめ、各市区町村はDisasterAreaとして保存する
func (c *DisasterConverter) Convert(resp *dto.BosaiDisasterResponse) []*DisasterWithAreas {
	if resp == nil {
		return nil
	}

	// 災害名+年でグループ化
	disasterMap := make(map[string]*DisasterWithAreas)

	for _, feature := range resp.Features {
		attrs := feature.Attributes

		// バリデーション
		if err := c.validateAttributes(&attrs); err != nil {
			slog.Warn("skipping invalid feature", "object_id", attrs.ObjectID, "error", err)
			continue
		}

		// 災害の一意キーを生成（名前+年+都道府県の組み合わせ）
		key := c.generateDisasterKey(&attrs)

		// 都道府県名から都道府県コードを取得
		prefCode := util.GetPrefectureCode(attrs.Prefecture)

		if existing, ok := disasterMap[key]; ok {
			// 既存の災害に被災地域を追加
			if attrs.City != "" {
				area := &model.DisasterArea{
					CityName: attrs.City,
				}
				existing.Areas = append(existing.Areas, area)
			}
		} else {
			// 新しい災害を作成
			disaster := &model.Disaster{
				Type:           c.ConvertDisasterType(attrs.DisasterType),
				Name:           attrs.DisasterName,
				Year:           attrs.Year,
				PrefectureCode: prefCode,
				CityName:       attrs.City,
			}

			dwa := &DisasterWithAreas{
				Disaster: disaster,
				Areas:    []*model.DisasterArea{},
			}

			// 市区町村がある場合はDisasterAreaに追加
			if attrs.City != "" {
				area := &model.DisasterArea{
					CityName: attrs.City,
				}
				dwa.Areas = append(dwa.Areas, area)
			}

			disasterMap[key] = dwa
		}
	}

	// mapをsliceに変換
	result := make([]*DisasterWithAreas, 0, len(disasterMap))
	for _, dwa := range disasterMap {
		result = append(result, dwa)
	}

	return result
}

// validateAttributes は属性のバリデーションを行う
func (c *DisasterConverter) validateAttributes(attrs *dto.BosaiAttributes) error {
	// 災害名がなくても年と都道府県があればOK
	if attrs.Year == 0 {
		return &ConversionError{Field: "year", Message: "year is zero"}
	}
	if attrs.Prefecture == "" {
		return &ConversionError{Field: "prefecture", Message: "prefecture is empty"}
	}
	return nil
}

// generateDisasterKey は災害の一意キーを生成する
func (c *DisasterConverter) generateDisasterKey(attrs *dto.BosaiAttributes) string {
	// 災害名があればそれを使用、なければ年+都道府県
	name := attrs.DisasterName
	if name == "" {
		name = "unknown"
	}
	return fmt.Sprintf("%s:%d:%s", name, attrs.Year, attrs.Prefecture)
}

// ConvertDisasterType は防災科研の災害種別コードをmodel.DisasterTypeに変換する
func (c *DisasterConverter) ConvertDisasterType(bosaiType int) model.DisasterType {
	switch bosaiType {
	case dto.BosaiDisasterTypeEarthquake: // 1: 地震
		return model.DisasterTypeEarthquake
	case dto.BosaiDisasterTypeTsunami: // 2: 津波
		return model.DisasterTypeTsunami
	case dto.BosaiDisasterTypeFlood: // 4: 風水害
		return model.DisasterTypeFlood
	case dto.BosaiDisasterTypeLandslide: // 5: 土砂災害
		return model.DisasterTypeLandslide
	case 6, 7, 8: // 台風関連
		return model.DisasterTypeTyphoon
	default:
		return model.DisasterTypeOther
	}
}

// ConversionError は変換エラーを表す
type ConversionError struct {
	Field   string
	Message string
}

func (e *ConversionError) Error() string {
	return e.Field + ": " + e.Message
}
