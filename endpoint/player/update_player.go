package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type UpdatePlayerCommand interface {
	Execute(ctx context.Context, input cmd.UpdatePlayerInput) (cmd.UpdatePlayerOutput, error)
}

type PutPlayerRequest struct {
	Name string `json:"name"`
}

type PutPlayerResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func NewPutPlayer(createPlayerCommand UpdatePlayerCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PutPlayerRequest]) (PutPlayerResponse, error) {
		playerId := localendpoint.MustPathVariable[uuid.UUID](r.Params(), localendpoint.PlayerId)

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

	return localendpoint.HandlerConfig[PutPlayerRequest, PutPlayerResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/player/{%s}", localendpoint.Tenant, localendpoint.PlayerId)),
		Method:  localendpoint.PUT,
		Handler: handler,
	}
}
