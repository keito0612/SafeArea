package request

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type SearchRequest struct {
	Address string `json:"address"`
}

func (r *SearchRequest) Rules() validation.Rules {
	return validation.For(r,
		rule.Field(&r.Address, rule.Required),
	)
}

type DisastersRequest struct {
	Address string `json:"address"`
}

func (r *DisastersRequest) Rules() validation.Rules {
	return validation.For(r,
		rule.Field(&r.Address, rule.Required),
	)
}
