package model

import (
	"time"

	laravelmodel "go.laravel.com/model"
)

type DisasterType string

const (
	DisasterTypeEarthquake DisasterType = "earthquake"
	DisasterTypeFlood      DisasterType = "flood"
	DisasterTypeTsunami    DisasterType = "tsunami"
	DisasterTypeLandslide  DisasterType = "landslide"
	DisasterTypeTyphoon    DisasterType = "typhoon"
	DisasterTypeOther      DisasterType = "other"
)

type Disaster struct {
	laravelmodel.Model

	ID           int64        `json:"id"`
	Type         DisasterType `json:"type"`
	Name         string       `json:"name"`
	Year         int          `json:"year"`
	Damage       *string      `json:"damage"`
	PrefectureID *int64       `json:"prefecture_id"`
	CityName     *string      `json:"city_name"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`

	Prefecture    *Prefecture    `json:"prefecture,omitzero" model:"belongs_to"`
	DisasterAreas []DisasterArea `json:"disaster_areas,omitzero" model:"has_many"`
}
