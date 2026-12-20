package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/internal/domain/model"
)

func Channels(channel *routing.Channels) {
	channel.Private("example-channel", func(_ *web.Request, _ *model.User) (bool, error) {
		return true, nil
	})
}
