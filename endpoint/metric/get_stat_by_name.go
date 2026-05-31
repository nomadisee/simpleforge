package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/query"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type GetStatByNameQuery interface {
	Execute(ctx context.Context, input query.GetStatByNameInput) (query.GetStatByNameOutput, error)
}

type GetStatByNameResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	Min  float64   `json:"min"`
	Max  float64   `json:"max"`
}

func NewGetStatByName(getStatQuery GetStatByNameQuery) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (GetStatByNameResponse, error) {
		name := localendpoint.MustQueryParam[string](r.Params(), localendpoint.StatName)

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

	return localendpoint.HandlerConfig[any, GetStatByNameResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/stat", localendpoint.Tenant),
		),
		Method:  localendpoint.GET,
		Handler: handler,
	}.WithQueryParams(
		localendpoint.StatName,
	)
}
