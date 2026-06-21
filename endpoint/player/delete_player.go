package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/lendpoint"

	"github.com/google/uuid"
)

type DeletePlayerCommand interface {
	Execute(ctx context.Context, input cmd.DeletePlayerInput) (cmd.DeletePlayerOutput, error)
}

type DeletePlayerResponse struct {
	Id uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
}

func NewDeletePlayer(deletePlayerCommand DeletePlayerCommand) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (DeletePlayerResponse, error) {
		response, err := deletePlayerCommand.Execute(
			ctx,
			cmd.DeletePlayerInput{
				Id: lendpoint.MustPathVariable[uuid.UUID](r.Params(), lendpoint.PlayerId),
			},
		)
		if err != nil {
			return DeletePlayerResponse{}, err
		}

		return DeletePlayerResponse{
			Id: response.Id,
		}, nil
	}

	return lendpoint.HandlerConfig[any, DeletePlayerResponse]{
		Path: lendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}", lendpoint.Tenant, lendpoint.PlayerId),
		),
		Method:  lendpoint.DELETE,
		Handler: handler,
	}
}
