package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type DeletePlayerCommand interface {
	Execute(ctx context.Context, input cmd.DeletePlayerInput) (cmd.DeletePlayerOutput, error)
}

type DeletePlayerResponse struct {
	Id uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
}

func NewDeletePlayer(deletePlayerCommand DeletePlayerCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (DeletePlayerResponse, error) {
		response, err := deletePlayerCommand.Execute(
			ctx,
			cmd.DeletePlayerInput{
				Id: localendpoint.MustPathVariable[uuid.UUID](r.Params(), localendpoint.PlayerId),
			},
		)
		if err != nil {
			return DeletePlayerResponse{}, err
		}

		return DeletePlayerResponse{
			Id: response.Id,
		}, nil
	}

	return localendpoint.HandlerConfig[any, DeletePlayerResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}", localendpoint.Tenant, localendpoint.PlayerId),
		),
		Method:  localendpoint.DELETE,
		Handler: handler,
	}
}
