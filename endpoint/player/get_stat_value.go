package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/query"
	"simpleforge/locallib/lendpoint"

	"github.com/google/uuid"
)

type GetStatValueQuery interface {
	Execute(ctx context.Context, input query.GetStatValueInput) (query.GetStatValueOutput, error)
}

type GetStatValueResponse struct {
	PlayerId uuid.UUID `json:"player_id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	StatName string    `json:"stat_name" example:"points"`
	Value    float64   `json:"value" example:"25"`
}

func NewGetStatValue(getStatValueQuery GetStatValueQuery) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (GetStatValueResponse, error) {
		response, err := getStatValueQuery.Execute(
			ctx,
			query.GetStatValueInput{
				PlayerId: lendpoint.MustPathVariable[uuid.UUID](r.Params(), lendpoint.PlayerId),
				StatName: lendpoint.MustQueryParam[string](r.Params(), lendpoint.StatName),
			},
		)
		if err != nil {
			return GetStatValueResponse{}, err
		}

		return GetStatValueResponse{
			PlayerId: response.PlayerId,
			StatName: response.StatName,
			Value:    response.Value,
		}, nil
	}

	return lendpoint.HandlerConfig[any, GetStatValueResponse]{
		Path: lendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}/stat_value", lendpoint.Tenant, lendpoint.PlayerId),
		),
		Method:  lendpoint.GET,
		Handler: handler,
	}.WithQueryParams(
		lendpoint.StatName,
	)
}
