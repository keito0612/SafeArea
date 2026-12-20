package seeders

import (
	"context"

	laravel "go.laravel.com"

	"app/database/factories"
	"app/internal/domain/model"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
	{Name: "prefectures", Run: seedPrefectures, WithoutEvents: true},
	{Name: "disasters", Run: seedDisasters, WithoutEvents: true},
}

func database(ctx context.Context) error {
	_, err := factories.User.Create(ctx, func(user *model.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
	})

	return err
}
