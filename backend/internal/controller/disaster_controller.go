package controller

import (
	"go.laravel.com/web"

	"app/internal/dto/request"
	"app/internal/dto/response"
	"app/internal/usecase"
)

type DisasterController struct {
	disasterUseCase usecase.DisasterUseCase
}

func NewDisasterController(disasterUseCase usecase.DisasterUseCase) *DisasterController {
	return &DisasterController{
		disasterUseCase: disasterUseCase,
	}
}

func (c *DisasterController) Index(r *web.Request) *web.Response {
	query, err := r.Query[request.DisastersRequest]()
	if err != nil {
		return response.WriteValidationError(nil)
	}

	result, err := c.disasterUseCase.GetDisasterHistory(r, query.Address)
	if err != nil {
		return response.WriteAddressNotFoundError()
	}

	return response.WriteSuccess(result)
}
