package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/lendpoint"

	"github.com/google/uuid"
)

type UpdatePlayerCommand interface {
	Execute(ctx context.Context, input cmd.UpdatePlayerInput) (cmd.UpdatePlayerOutput, error)
}

type PutPlayerRequest struct {
	Name string `json:"name" example:"Kaede"`
}

type PutPlayerResponse struct {
	Id   uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name string    `json:"name" example:"Kaede"`
}

func NewPutPlayer(createPlayerCommand UpdatePlayerCommand) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[PutPlayerRequest]) (PutPlayerResponse, error) {
		playerId := lendpoint.MustPathVariable[uuid.UUID](r.Params(), lendpoint.PlayerId)

		response, err := createPlayerCommand.Execute(
			ctx,
			cmd.UpdatePlayerInput{
				Id:   playerId,
				Name: r.Body.Name,
			},
		)
		if err != nil {
			return PutPlayerResponse{}, err
		}

		return PutPlayerResponse{
			Id:   response.Id,
			Name: response.Name,
		}, nil
	}

	return lendpoint.HandlerConfig[PutPlayerRequest, PutPlayerResponse]{
		Path:    lendpoint.Path(fmt.Sprintf("/tenant/{%s}/player/{%s}", lendpoint.Tenant, lendpoint.PlayerId)),
		Method:  lendpoint.PUT,
		Handler: handler,
	}
}
