package factories

import (
	"go.laravel.com/factory"

	"app/internal/domain/model"
)

var User = factory.New(func(fake *factory.Faker) model.User {
	return model.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *model.User) {
	user.EmailVerifiedAt = nil
}
