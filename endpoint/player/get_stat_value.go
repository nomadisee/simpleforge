package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/query"
	"simpleforge/locallib/localendpoint"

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

func NewGetStatValue(getStatValueQuery GetStatValueQuery) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (GetStatValueResponse, error) {
		response, err := getStatValueQuery.Execute(
			ctx,
			query.GetStatValueInput{
				PlayerId: localendpoint.MustPathVariable[uuid.UUID](r.Params(), localendpoint.PlayerId),
				StatName: localendpoint.MustQueryParam[string](r.Params(), localendpoint.StatName),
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

	return localendpoint.HandlerConfig[any, GetStatValueResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}/stat_value", localendpoint.Tenant, localendpoint.PlayerId),
		),
		Method:  localendpoint.GET,
		Handler: handler,
	}.WithQueryParams(
		localendpoint.StatName,
	)
}
