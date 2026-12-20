package factories

import (
	"go.laravel.com/factory"

	"app/internal/domain/model"
)

var Disaster = factory.New(func(fake *factory.Faker) model.Disaster {
	return model.Disaster{
		Type:     model.DisasterTypeEarthquake,
		Name:     fake.Sentence(),
		Year:     2020,
		Damage:   nil,
		CityName: nil,
	}
})

var DisasterArea = factory.New(func(fake *factory.Faker) model.DisasterArea {
	return model.DisasterArea{
		DisasterID:    1,
		CityName:      fake.City(),
		DamageSummary: nil,
	}
})
