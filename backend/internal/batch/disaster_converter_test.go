package batch

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/isobekeito/safearea/internal/domain/model"
	dto "github.com/isobekeito/safearea/internal/dto/external"
)

func TestDisasterConverter_Convert_Success(t *testing.T) {
	// Arrange
	converter := NewDisasterConverter()
	resp := &dto.BosaiDisasterResponse{
		Features: []dto.BosaiFeature{
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     1,
					DisasterName: "東日本大震災",
					DisasterType: dto.BosaiDisasterTypeEarthquake,
					Year:         2011,
					Prefecture:   "宮城県",
					City:         "仙台市",
				},
			},
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     2,
					DisasterName: "令和元年東日本台風",
					DisasterType: 6, // 台風関連
					Year:         2019,
					Prefecture:   "東京都",
					City:         "世田谷区",
				},
			},
		},
	}

	// Act
	disastersWithAreas := converter.Convert(resp)

	// Assert
	require.Len(t, disastersWithAreas, 2)

	// 順序は不定なので、名前でチェック
	disasterMap := make(map[string]*DisasterWithAreas)
	for _, dwa := range disastersWithAreas {
		disasterMap[dwa.Disaster.Name] = dwa
	}

	dwa1 := disasterMap["東日本大震災"]
	require.NotNil(t, dwa1)
	assert.Equal(t, model.DisasterTypeEarthquake, dwa1.Disaster.Type)
	assert.Equal(t, 2011, dwa1.Disaster.Year)
	assert.Equal(t, "04", dwa1.Disaster.PrefectureCode)
	require.Len(t, dwa1.Areas, 1)
	assert.Equal(t, "仙台市", dwa1.Areas[0].CityName)

	dwa2 := disasterMap["令和元年東日本台風"]
	require.NotNil(t, dwa2)
	assert.Equal(t, model.DisasterTypeTyphoon, dwa2.Disaster.Type)
	assert.Equal(t, 2019, dwa2.Disaster.Year)
}

func TestDisasterConverter_Convert_GroupsByDisasterKey(t *testing.T) {
	// Arrange: 同じ災害名+年+都道府県で複数の市区町村
	converter := NewDisasterConverter()
	resp := &dto.BosaiDisasterResponse{
		Features: []dto.BosaiFeature{
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     1,
					DisasterName: "東日本大震災",
					DisasterType: dto.BosaiDisasterTypeEarthquake,
					Year:         2011,
					Prefecture:   "宮城県",
					City:         "仙台市",
				},
			},
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     2,
					DisasterName: "東日本大震災",
					DisasterType: dto.BosaiDisasterTypeEarthquake,
					Year:         2011,
					Prefecture:   "宮城県",
					City:         "石巻市",
				},
			},
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     3,
					DisasterName: "東日本大震災",
					DisasterType: dto.BosaiDisasterTypeEarthquake,
					Year:         2011,
					Prefecture:   "宮城県",
					City:         "気仙沼市",
				},
			},
		},
	}

	// Act
	disastersWithAreas := converter.Convert(resp)

	// Assert: 1つの災害に3つの被災地域
	require.Len(t, disastersWithAreas, 1)

	dwa := disastersWithAreas[0]
	assert.Equal(t, "東日本大震災", dwa.Disaster.Name)
	assert.Equal(t, model.DisasterTypeEarthquake, dwa.Disaster.Type)
	require.Len(t, dwa.Areas, 3)

	// 市区町村名を確認
	cityNames := make([]string, len(dwa.Areas))
	for i, area := range dwa.Areas {
		cityNames[i] = area.CityName
	}
	assert.Contains(t, cityNames, "仙台市")
	assert.Contains(t, cityNames, "石巻市")
	assert.Contains(t, cityNames, "気仙沼市")
}

func TestDisasterConverter_Convert_NilResponse(t *testing.T) {
	// Arrange
	converter := NewDisasterConverter()

	// Act
	disastersWithAreas := converter.Convert(nil)

	// Assert
	assert.Nil(t, disastersWithAreas)
}

func TestDisasterConverter_Convert_EmptyFeatures(t *testing.T) {
	// Arrange
	converter := NewDisasterConverter()
	resp := &dto.BosaiDisasterResponse{
		Features: []dto.BosaiFeature{},
	}

	// Act
	disastersWithAreas := converter.Convert(resp)

	// Assert
	assert.Empty(t, disastersWithAreas)
}

func TestDisasterConverter_Convert_SkipsInvalidData(t *testing.T) {
	// Arrange
	converter := NewDisasterConverter()
	resp := &dto.BosaiDisasterResponse{
		Features: []dto.BosaiFeature{
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     1,
					DisasterName: "", // 空の名前でも都道府県と年があればOK
					DisasterType: dto.BosaiDisasterTypeEarthquake,
					Year:         0, // 年が0 - スキップされる
					Prefecture:   "宮城県",
				},
			},
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     2,
					DisasterName: "有効な災害",
					DisasterType: dto.BosaiDisasterTypeEarthquake,
					Year:         2020,
					Prefecture:   "東京都",
					City:         "渋谷区",
				},
			},
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     3,
					DisasterName: "都道府県なし災害",
					DisasterType: dto.BosaiDisasterTypeEarthquake,
					Year:         2020,
					Prefecture:   "", // 都道府県が空 - スキップされる
				},
			},
		},
	}

	// Act
	disastersWithAreas := converter.Convert(resp)

	// Assert
	require.Len(t, disastersWithAreas, 1)
	assert.Equal(t, "有効な災害", disastersWithAreas[0].Disaster.Name)
}

func TestDisasterConverter_ConvertDisasterType(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected model.DisasterType
	}{
		{"地震", dto.BosaiDisasterTypeEarthquake, model.DisasterTypeEarthquake},
		{"津波", dto.BosaiDisasterTypeTsunami, model.DisasterTypeTsunami},
		{"風水害", dto.BosaiDisasterTypeFlood, model.DisasterTypeFlood},
		{"土砂災害", dto.BosaiDisasterTypeLandslide, model.DisasterTypeLandslide},
		{"台風関連6", 6, model.DisasterTypeTyphoon},
		{"台風関連7", 7, model.DisasterTypeTyphoon},
		{"台風関連8", 8, model.DisasterTypeTyphoon},
		{"火山", dto.BosaiDisasterTypeVolcano, model.DisasterTypeOther},
		{"雪害", dto.BosaiDisasterTypeSnow, model.DisasterTypeOther},
		{"その他", 99, model.DisasterTypeOther},
		{"ゼロ", 0, model.DisasterTypeOther},
	}

	converter := NewDisasterConverter()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Act
			result := converter.ConvertDisasterType(tt.input)

			// Assert
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDisasterConverter_Convert_MissingPrefecture(t *testing.T) {
	// Arrange
	converter := NewDisasterConverter()
	resp := &dto.BosaiDisasterResponse{
		Features: []dto.BosaiFeature{
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     1,
					DisasterName: "テスト災害",
					DisasterType: dto.BosaiDisasterTypeEarthquake,
					Year:         2020,
					Prefecture:   "", // 空の都道府県 - スキップされる
				},
			},
		},
	}

	// Act
	disastersWithAreas := converter.Convert(resp)

	// Assert
	assert.Empty(t, disastersWithAreas)
}

func TestDisasterConverter_Convert_GroupsByNameYearPref(t *testing.T) {
	// Arrange: 名前+年+都道府県でグループ化
	converter := NewDisasterConverter()
	resp := &dto.BosaiDisasterResponse{
		Features: []dto.BosaiFeature{
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     1,
					DisasterName: "台風19号",
					DisasterType: 6, // 台風関連
					Year:         2019,
					Prefecture:   "東京都",
					City:         "世田谷区",
				},
			},
			{
				Attributes: dto.BosaiAttributes{
					ObjectID:     2,
					DisasterName: "台風19号",
					DisasterType: 6, // 台風関連
					Year:         2019,
					Prefecture:   "東京都",
					City:         "大田区",
				},
			},
		},
	}

	// Act
	disastersWithAreas := converter.Convert(resp)

	// Assert: 同じ名前+年+都道府県なので1つにグループ化
	require.Len(t, disastersWithAreas, 1)
	require.Len(t, disastersWithAreas[0].Areas, 2)
}

func TestConversionError_Error(t *testing.T) {
	// Arrange
	err := &ConversionError{
		Field:   "disaster_name",
		Message: "disaster name is empty",
	}

	// Act
	result := err.Error()

	// Assert
	assert.Equal(t, "disaster_name: disaster name is empty", result)
}
