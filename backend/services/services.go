package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/internal/controller"
	"app/internal/infrastructure/external"
	"app/internal/infrastructure/persistence"
	"app/internal/usecase"
)

type Services struct {
	HealthController   *controller.HealthController
	SearchController   *controller.SearchController
	DisasterController *controller.DisasterController
}

func New(env *config.Env, app *laravel.App) Services {
	geocodingClient := external.NewGeocodingClient()
	riskDataProvider := external.NewRiskDataProviderFromEnv()
	disasterRepo := persistence.NewDisasterRepository()

	searchUseCase := usecase.NewSearchUseCase(geocodingClient, riskDataProvider, disasterRepo)
	disasterUseCase := usecase.NewDisasterUseCase(geocodingClient, disasterRepo)

	return Services{
		HealthController:   controller.NewHealthController(),
		SearchController:   controller.NewSearchController(searchUseCase),
		DisasterController: controller.NewDisasterController(disasterUseCase),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
