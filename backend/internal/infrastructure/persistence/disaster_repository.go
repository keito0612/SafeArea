package persistence

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/isobekeito/safearea/internal/domain/model"
	"github.com/isobekeito/safearea/internal/domain/repository"
)

// disasterRepositoryImpl はDisasterRepositoryの実装
type disasterRepositoryImpl struct {
	db *gorm.DB
}

// NewDisasterRepository はDisasterRepositoryの新しいインスタンスを作成する
func NewDisasterRepository(db *gorm.DB) repository.DisasterRepository {
	return &disasterRepositoryImpl{db: db}
}

// FindByPrefecture は都道府県コードで災害を検索する
func (r *disasterRepositoryImpl) FindByPrefecture(ctx context.Context, prefCode string) ([]*model.Disaster, error) {
	var disasters []*model.Disaster
	if err := r.db.WithContext(ctx).
		Where("prefecture_code = ?", prefCode).
		Order("year DESC").
		Find(&disasters).Error; err != nil {
		return nil, fmt.Errorf("failed to find disasters by prefecture: %w", err)
	}
	return disasters, nil
}

// FindByCity は都道府県コードと市区町村名で災害を検索する
func (r *disasterRepositoryImpl) FindByCity(ctx context.Context, prefCode, cityName string) ([]*model.Disaster, error) {
	var disasters []*model.Disaster

	// LEFT JOINで1回のクエリにまとめる
	// disasters.city_name または disaster_areas.city_name のどちらかにマッチすればOK
	if err := r.db.WithContext(ctx).
		Distinct().
		Joins("LEFT JOIN disaster_areas ON disaster_areas.disaster_id = disasters.id").
		Where("disasters.prefecture_code = ? AND (disasters.city_name LIKE ? OR disaster_areas.city_name LIKE ?)",
			prefCode, "%"+cityName+"%", "%"+cityName+"%").
		Order("disasters.year DESC").
		Find(&disasters).Error; err != nil {
		return nil, fmt.Errorf("failed to find disasters by city: %w", err)
	}

	return disasters, nil
}

// FindByID はIDで災害を取得する
func (r *disasterRepositoryImpl) FindByID(ctx context.Context, id int64) (*model.Disaster, error) {
	var disaster model.Disaster
	if err := r.db.WithContext(ctx).
		Preload("DisasterAreas").
		First(&disaster, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find disaster by id: %w", err)
	}
	return &disaster, nil
}

// CreateDisasterWithAreas は災害とその被災地域を作成する
func (r *disasterRepositoryImpl) CreateDisasterWithAreas(ctx context.Context, disaster *model.Disaster, areas []*model.DisasterArea) error {
	err := r.db.WithContext(ctx).Transaction(
		func(tx *gorm.DB) error {
			// 災害を作成
			if err := tx.Create(disaster).Error; err != nil {
				return fmt.Errorf("failed to create disaster: %w", err)
			}

			// 被災地域を作成（災害IDを設定）
			if len(areas) > 0 {
				for _, area := range areas {
					area.DisasterID = disaster.ID
				}
				if err := tx.Create(&areas).Error; err != nil {
					return fmt.Errorf("failed to create disaster areas: %w", err)
				}
			}

			return nil
		})
	if err != nil {
		return fmt.Errorf("failed to create disaster with areas: %w", err)
	}
	return nil
}
