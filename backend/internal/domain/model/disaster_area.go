package model

import (
	"time"

	laravelmodel "go.laravel.com/model"
)

type DisasterArea struct {
	laravelmodel.Model

	ID            int64     `json:"id"`
	DisasterID    int64     `json:"disaster_id"`
	PrefectureID  *int64    `json:"prefecture_id"`
	CityName      string    `json:"city_name"`
	DamageSummary *string   `json:"damage_summary"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Disaster   *Disaster   `json:"disaster,omitzero" model:"belongs_to"`
	Prefecture *Prefecture `json:"prefecture,omitzero" model:"belongs_to"`
}
