package controller

import (
	"go.laravel.com/web"

	"app/internal/dto/response"
)

type HealthController struct{}

func NewHealthController() *HealthController {
	return &HealthController{}
}

type HealthResponse struct {
	Status string `json:"status"`
}

func (c *HealthController) Show(r *web.Request) *web.Response {
	return response.WriteSuccess(HealthResponse{
		Status: "ok",
	})
}
