package controller

import (
	"go.laravel.com/web"

	"app/internal/dto/request"
	"app/internal/dto/response"
	"app/internal/usecase"
)

type SearchController struct {
	searchUseCase usecase.SearchUseCase
}

func NewSearchController(searchUseCase usecase.SearchUseCase) *SearchController {
	return &SearchController{
		searchUseCase: searchUseCase,
	}
}

func (c *SearchController) Show(r *web.Request) *web.Response {
	query, err := r.Query[request.SearchRequest]()
	if err != nil {
		return response.WriteValidationError(nil)
	}

	result, err := c.searchUseCase.Search(r, query.Address)
	if err != nil {
		return response.WriteAddressNotFoundError()
	}

	return response.WriteSuccess(result)
}
