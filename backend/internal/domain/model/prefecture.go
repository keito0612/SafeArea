package model

import (
	"time"

	laravelmodel "go.laravel.com/model"
)

type Prefecture struct {
	laravelmodel.Model

	ID        int64     `json:"id"`
	Code      string    `json:"code"`       // 01-47
	Name      string    `json:"name"`       // 都道府県名
	NameKana  string    `json:"name_kana"`  // ふりがな
	Region    *string   `json:"region"`     // 地方名
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	DisasterAreas []DisasterArea `json:"disaster_areas,omitzero" model:"has_many"`
}

// 地方区分
const (
	RegionHokkaido = "北海道"
	RegionTohoku   = "東北"
	RegionKanto    = "関東"
	RegionChubu    = "中部"
	RegionKinki    = "近畿"
	RegionChugoku  = "中国"
	RegionShikoku  = "四国"
	RegionKyushu   = "九州"
)
