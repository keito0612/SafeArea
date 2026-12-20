package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/services"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/health", func(r *web.Request) *web.Response {
		return services.From(r).HealthController.Show(r)
	})

	route.Prefix("/search").Group(func(route *routing.Router) {
		route.Get("/", func(r *web.Request) *web.Response {
			return services.From(r).SearchController.Show(r)
		})

		route.Get("/disasters", func(r *web.Request) *web.Response {
			return services.From(r).DisasterController.Index(r)
		})

	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
