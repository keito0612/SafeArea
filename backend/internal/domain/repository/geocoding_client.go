package repository

import (
	"context"
)

type Coordinates struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type GeocodingResult struct {
	Coordinates Coordinates `json:"coordinates"`
	AddressCode string      `json:"address_code"`
}

type GeocodingClient interface {
	Geocode(ctx context.Context, address string) (*GeocodingResult, error)
}
