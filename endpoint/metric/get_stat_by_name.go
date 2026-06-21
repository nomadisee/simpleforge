package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/query"
	"simpleforge/locallib/lendpoint"

	"github.com/google/uuid"
)

type GetStatByNameQuery interface {
	Execute(ctx context.Context, input query.GetStatByNameInput) (query.GetStatByNameOutput, error)
}

type GetStatByNameResponse struct {
	Id   uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name string    `json:"name" example:"points"`
	Min  float64   `json:"min" example:"0"`
	Max  float64   `json:"max" example:"100"`
}

func NewGetStatByName(getStatQuery GetStatByNameQuery) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (GetStatByNameResponse, error) {
		name := lendpoint.MustQueryParam[string](r.Params(), lendpoint.StatName)

		response, err := getStatQuery.Execute(
			ctx,
			query.GetStatByNameInput{
				Name: name,
			},
		)
		if err != nil {
			return GetStatByNameResponse{}, err
		}

		return GetStatByNameResponse{
			Id:   response.Id,
			Name: response.Name,
			Min:  response.Min,
			Max:  response.Max,
		}, nil
	}

	return lendpoint.HandlerConfig[any, GetStatByNameResponse]{
		Path: lendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/stat", lendpoint.Tenant),
		),
		Method:  lendpoint.GET,
		Handler: handler,
	}.WithQueryParams(
		lendpoint.StatName,
	)
}
