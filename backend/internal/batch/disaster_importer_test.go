package batch

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/isobekeito/safearea/internal/domain/model"
	dto "github.com/isobekeito/safearea/internal/dto/external"
	"github.com/isobekeito/safearea/internal/dto/response"
)

// mockBosaiClient はBosaiClientのモック
type mockBosaiClient struct {
	responses []*dto.BosaiDisasterResponse
	errors    []error
	callCount int
}

func (m *mockBosaiClient) FetchDisasters(ctx context.Context, offset, limit int) (*dto.BosaiDisasterResponse, error) {
	idx := m.callCount
	m.callCount++

	if idx < len(m.errors) && m.errors[idx] != nil {
		return nil, m.errors[idx]
	}

	if idx < len(m.responses) {
		return m.responses[idx], nil
	}

	return &dto.BosaiDisasterResponse{Features: []dto.BosaiFeature{}}, nil
}

// mockDisasterUseCase はDisasterUseCaseのモック
type mockDisasterUseCase struct {
	savedDisasters []*model.Disaster
	savedAreas     [][]*model.DisasterArea
	createError    error
}

func (m *mockDisasterUseCase) GetDisasterHistory(ctx context.Context, address string) (*response.DisasterHistoryResponse, error) {
	return &response.DisasterHistoryResponse{}, nil
}

func (m *mockDisasterUseCase) CreateDisasterWithAreas(ctx context.Context, disaster *model.Disaster, areas []*model.DisasterArea) error {
	if m.createError != nil {
		return m.createError
	}
	m.savedDisasters = append(m.savedDisasters, disaster)
	m.savedAreas = append(m.savedAreas, areas)
	return nil
}

func TestDisasterImporter_Run_Success(t *testing.T) {
	// Arrange
	client := &mockBosaiClient{
		responses: []*dto.BosaiDisasterResponse{
			{
				Features: []dto.BosaiFeature{
					{Attributes: dto.BosaiAttributes{ObjectID: 1, DisasterName: "災害1", DisasterType: dto.BosaiDisasterTypeEarthquake, Year: 2020, Prefecture: "東京都", City: "渋谷区"}},
					{Attributes: dto.BosaiAttributes{ObjectID: 2, DisasterName: "災害2", DisasterType: 6, Year: 2019, Prefecture: "神奈川県", City: "横浜市"}},
				},
			},
		},
	}
	useCase := &mockDisasterUseCase{}
	importer := NewDisasterImporter(client, useCase, WithPageSize(100), WithBatchSize(10))

	// Act
	result, err := importer.Run(context.Background())

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 2, result.TotalFetched)
	assert.Equal(t, 2, result.TotalConverted)
	assert.Equal(t, 2, result.TotalSaved)
	assert.Equal(t, 2, result.TotalAreas)
	assert.Equal(t, 0, result.TotalErrors)
	assert.Len(t, useCase.savedDisasters, 2)
}

func TestDisasterImporter_Run_WithDisasterAreas(t *testing.T) {
	// Arrange: 同じ災害名+年+都道府県で複数の市区町村
	client := &mockBosaiClient{
		responses: []*dto.BosaiDisasterResponse{
			{
				Features: []dto.BosaiFeature{
					{Attributes: dto.BosaiAttributes{ObjectID: 1, DisasterName: "東日本大震災", DisasterType: dto.BosaiDisasterTypeEarthquake, Year: 2011, Prefecture: "宮城県", City: "仙台市"}},
					{Attributes: dto.BosaiAttributes{ObjectID: 2, DisasterName: "東日本大震災", DisasterType: dto.BosaiDisasterTypeEarthquake, Year: 2011, Prefecture: "宮城県", City: "石巻市"}},
					{Attributes: dto.BosaiAttributes{ObjectID: 3, DisasterName: "東日本大震災", DisasterType: dto.BosaiDisasterTypeEarthquake, Year: 2011, Prefecture: "宮城県", City: "気仙沼市"}},
				},
			},
		},
	}
	useCase := &mockDisasterUseCase{}
	importer := NewDisasterImporter(client, useCase)

	// Act
	result, err := importer.Run(context.Background())

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 3, result.TotalFetched)
	assert.Equal(t, 1, result.TotalConverted) // 1つの災害に集約
	assert.Equal(t, 1, result.TotalSaved)
	assert.Equal(t, 3, result.TotalAreas) // 3つの被災地域
	assert.Len(t, useCase.savedDisasters, 1)
	assert.Len(t, useCase.savedAreas, 1)
	assert.Len(t, useCase.savedAreas[0], 3) // 3つの被災地域
}

func TestDisasterImporter_Run_MultiplePages(t *testing.T) {
	// Arrange
	client := &mockBosaiClient{
		responses: []*dto.BosaiDisasterResponse{
			{
				Features: []dto.BosaiFeature{
					{Attributes: dto.BosaiAttributes{ObjectID: 1, DisasterName: "災害1", DisasterType: dto.BosaiDisasterTypeEarthquake, Year: 2020, Prefecture: "東京都", City: "渋谷区"}},
					{Attributes: dto.BosaiAttributes{ObjectID: 2, DisasterName: "災害2", DisasterType: 6, Year: 2019, Prefecture: "神奈川県", City: "横浜市"}},
				},
			},
			{
				Features: []dto.BosaiFeature{
					{Attributes: dto.BosaiAttributes{ObjectID: 3, DisasterName: "災害3", DisasterType: dto.BosaiDisasterTypeFlood, Year: 2018, Prefecture: "新潟県", City: "新潟市"}},
				},
			},
		},
	}
	useCase := &mockDisasterUseCase{}
	importer := NewDisasterImporter(client, useCase, WithPageSize(2), WithBatchSize(10))

	// Act
	result, err := importer.Run(context.Background())

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 3, result.TotalFetched)
	assert.Equal(t, 3, result.TotalConverted)
	assert.Equal(t, 3, result.TotalSaved)
	assert.Equal(t, 2, client.callCount)
}

func TestDisasterImporter_Run_WithLimit(t *testing.T) {
	// Arrange
	client := &mockBosaiClient{
		responses: []*dto.BosaiDisasterResponse{
			{
				Features: []dto.BosaiFeature{
					{Attributes: dto.BosaiAttributes{ObjectID: 1, DisasterName: "災害1", DisasterType: dto.BosaiDisasterTypeEarthquake, Year: 2020, Prefecture: "東京都", City: "渋谷区"}},
					{Attributes: dto.BosaiAttributes{ObjectID: 2, DisasterName: "災害2", DisasterType: 6, Year: 2019, Prefecture: "神奈川県", City: "横浜市"}},
				},
			},
		},
	}
	useCase := &mockDisasterUseCase{}
	importer := NewDisasterImporter(client, useCase, WithPageSize(100), WithLimit(50))

	// Act
	result, err := importer.Run(context.Background())

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 2, result.TotalFetched)
	assert.Equal(t, 1, client.callCount)
}

func TestDisasterImporter_Run_DryRun(t *testing.T) {
	// Arrange
	client := &mockBosaiClient{
		responses: []*dto.BosaiDisasterResponse{
			{
				Features: []dto.BosaiFeature{
					{Attributes: dto.BosaiAttributes{ObjectID: 1, DisasterName: "災害1", DisasterType: dto.BosaiDisasterTypeEarthquake, Year: 2020, Prefecture: "東京都", City: "渋谷区"}},
				},
			},
		},
	}
	useCase := &mockDisasterUseCase{}
	importer := NewDisasterImporter(client, useCase, WithDryRun(true))

	// Act
	result, err := importer.Run(context.Background())

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 1, result.TotalFetched)
	assert.Equal(t, 1, result.TotalConverted)
	assert.Equal(t, 1, result.TotalSaved)
	assert.Equal(t, 1, result.TotalAreas)
	assert.Empty(t, useCase.savedDisasters) // 実際にはDBに保存されない
}

func TestDisasterImporter_Run_SkipsInvalidData(t *testing.T) {
	// Arrange
	client := &mockBosaiClient{
		responses: []*dto.BosaiDisasterResponse{
			{
				Features: []dto.BosaiFeature{
					{Attributes: dto.BosaiAttributes{ObjectID: 1, DisasterName: "有効な災害", DisasterType: dto.BosaiDisasterTypeEarthquake, Year: 2020, Prefecture: "東京都", City: "渋谷区"}},
					{Attributes: dto.BosaiAttributes{ObjectID: 2, DisasterName: "", DisasterType: 6, Year: 2019, Prefecture: ""}},                                     // 都道府県が空
					{Attributes: dto.BosaiAttributes{ObjectID: 3, DisasterName: "年なし災害", DisasterType: dto.BosaiDisasterTypeFlood, Year: 0, Prefecture: "新潟県"}}, // 年が0
				},
			},
		},
	}
	useCase := &mockDisasterUseCase{}
	importer := NewDisasterImporter(client, useCase)

	// Act
	result, err := importer.Run(context.Background())

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 3, result.TotalFetched)
	assert.Equal(t, 1, result.TotalConverted)
	assert.Equal(t, 1, result.TotalSaved)
	assert.Equal(t, 2, result.TotalSkipped)
}

func TestDisasterImporter_Run_APIError(t *testing.T) {
	// Arrange
	client := &mockBosaiClient{
		errors: []error{errors.New("API error")},
	}
	useCase := &mockDisasterUseCase{}
	importer := NewDisasterImporter(client, useCase)

	// Act
	result, err := importer.Run(context.Background())

	// Assert
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "failed to fetch disasters")
}

func TestDisasterImporter_Run_UseCaseError(t *testing.T) {
	// Arrange
	client := &mockBosaiClient{
		responses: []*dto.BosaiDisasterResponse{
			{
				Features: []dto.BosaiFeature{
					{Attributes: dto.BosaiAttributes{ObjectID: 1, DisasterName: "災害1", DisasterType: dto.BosaiDisasterTypeEarthquake, Year: 2020, Prefecture: "東京都", City: "渋谷区"}},
				},
			},
		},
	}
	useCase := &mockDisasterUseCase{createError: errors.New("usecase error")}
	importer := NewDisasterImporter(client, useCase)

	// Act
	result, err := importer.Run(context.Background())

	// Assert
	require.NoError(t, err) // UseCase保存エラーは処理を中断しない
	assert.Equal(t, 1, result.TotalFetched)
	assert.Equal(t, 1, result.TotalConverted)
	assert.Equal(t, 0, result.TotalSaved)
	assert.Equal(t, 1, result.TotalErrors)
}

func TestDisasterImporter_Run_ContextCancelled(t *testing.T) {
	// Arrange
	client := &mockBosaiClient{
		responses: []*dto.BosaiDisasterResponse{
			{
				Features: []dto.BosaiFeature{
					{Attributes: dto.BosaiAttributes{ObjectID: 1, DisasterName: "災害1", DisasterType: dto.BosaiDisasterTypeEarthquake, Year: 2020, Prefecture: "東京都", City: "渋谷区"}},
				},
			},
		},
	}
	useCase := &mockDisasterUseCase{}
	importer := NewDisasterImporter(client, useCase)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Act
	result, err := importer.Run(ctx)

	// Assert
	require.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "import cancelled")
}
