package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/query"
	"simpleforge/locallib/lendpoint"

	"github.com/google/uuid"
)

type GetPlayerByIdQuery interface {
	Execute(ctx context.Context, input query.GetPlayerByIdInput) (query.GetPlayerByIdOutput, error)
}

type GetPlayerByIdResponse struct {
	Id   uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name string    `json:"name" example:"Zec"`
}

func NewGetPlayerById(getPlayerByIdQuery GetPlayerByIdQuery) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (GetPlayerByIdResponse, error) {
		response, err := getPlayerByIdQuery.Execute(
			ctx,
			query.GetPlayerByIdInput{
				Id: lendpoint.MustPathVariable[uuid.UUID](r.Params(), lendpoint.PlayerId),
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

	return lendpoint.HandlerConfig[any, GetPlayerByIdResponse]{
		Path: lendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}", lendpoint.Tenant, lendpoint.PlayerId),
		),
		Method:  lendpoint.GET,
		Handler: handler,
	}
}
