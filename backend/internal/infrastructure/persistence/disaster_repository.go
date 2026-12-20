package persistence

import (
	"context"

	laravelmodel "go.laravel.com/model"

	domainmodel "app/internal/domain/model"
	"app/internal/domain/repository"
)

type disasterRepositoryImpl struct{}

func NewDisasterRepository() repository.DisasterRepository {
	return &disasterRepositoryImpl{}
}

func (r *disasterRepositoryImpl) FindByPrefectureID(ctx context.Context, prefID int64) ([]domainmodel.Disaster, error) {
	disasters, err := laravelmodel.Query[domainmodel.Disaster]().
		WhereEq("prefecture_id", prefID).
		OrderByDesc("year").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	return disasters, nil
}

func (r *disasterRepositoryImpl) CountByPrefectureID(ctx context.Context, prefID int64) (int, error) {
	count, err := laravelmodel.Query[domainmodel.Disaster]().
		WhereEq("prefecture_id", prefID).
		Count(ctx)
	if err != nil {
		return 0, err
	}
	return int(count), nil
}

func (r *disasterRepositoryImpl) FindPrefectureByCode(ctx context.Context, code string) (*domainmodel.Prefecture, error) {
	pref, err := laravelmodel.Query[domainmodel.Prefecture]().
		WhereEq("code", code).
		First(ctx)
	if err != nil {
		return nil, err
	}
	return &pref, nil
}
