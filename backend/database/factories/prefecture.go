package factories

import (
	"go.laravel.com/factory"

	"app/internal/domain/model"
)

var Prefecture = factory.New(func(fake *factory.Faker) model.Prefecture {
	return model.Prefecture{
		Code:     "13",
		Name:     "東京都",
		NameKana: "とうきょうと",
		Region:   nil,
	}
})
