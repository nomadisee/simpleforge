package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/query"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type GetPlayerByIdQuery interface {
	Execute(ctx context.Context, input query.GetPlayerByIdInput) (query.GetPlayerByIdOutput, error)
}

type GetPlayerByIdResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func NewGetPlayerById(getPlayerByIdQuery GetPlayerByIdQuery) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (GetPlayerByIdResponse, error) {
		response, err := getPlayerByIdQuery.Execute(
			ctx,
			query.GetPlayerByIdInput{
				Id: localendpoint.MustPathVariable[uuid.UUID](r.Params(), localendpoint.PlayerId),
			},
		)
		if err != nil {
			return GetPlayerByIdResponse{}, err
		}

		return GetPlayerByIdResponse{
			Id:   response.Id,
			Name: response.Name,
		}, nil
	}

	return localendpoint.HandlerConfig[any, GetPlayerByIdResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}", localendpoint.Tenant, localendpoint.PlayerId),
		),
		Method:  localendpoint.GET,
		Handler: handler,
	}
}
