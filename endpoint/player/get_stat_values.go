package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/query"
	"simpleforge/locallib/lendpoint"
	"simpleforge/locallib/lslice"

	"github.com/google/uuid"
)

type GetStatValuesQuery interface {
	Execute(ctx context.Context, input query.GetStatValuesInput) (query.GetStatValuesOutput, error)
}

type GetStatValuesValueResponse struct {
	Name  string  `json:"name" example:"points"`
	Value float64 `json:"value" example:"25"`
}

type GetStatValuesResponse struct {
	PlayerId uuid.UUID                    `json:"player_id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Values   []GetStatValuesValueResponse `json:"values"`
}

func NewGetStatValues(getStatValuesQuery GetStatValuesQuery) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (GetStatValuesResponse, error) {
		response, err := getStatValuesQuery.Execute(
			ctx,
			query.GetStatValuesInput{
				PlayerId: lendpoint.MustPathVariable[uuid.UUID](r.Params(), lendpoint.PlayerId),
			},
		)
		if err != nil {
			return GetStatValuesResponse{}, err
		}

		return GetStatValuesResponse{
			PlayerId: response.PlayerId,
			Values: lslice.Map(response.Values, func(value query.GetStatValuesValueOutput) GetStatValuesValueResponse {
				return GetStatValuesValueResponse{
					Name:  value.Name,
					Value: value.Value,
				}
			}),
		}, nil
	}

	return lendpoint.HandlerConfig[any, GetStatValuesResponse]{
		Path: lendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}/stat_values", lendpoint.Tenant, lendpoint.PlayerId),
		),
		Method:  lendpoint.GET,
		Handler: handler,
	}
}
