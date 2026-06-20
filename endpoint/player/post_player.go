package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type CreatePlayerCommand interface {
	Execute(ctx context.Context, input cmd.CreatePlayerInput) (cmd.CreatePlayerOutput, error)
}

type PostPlayerRequest struct {
	Name string `json:"name" example:"Zec"`
}

type PostPlayerResponse struct {
	Id   uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name string    `json:"name" example:"Zec"`
}

func NewPostPlayer(createPlayerCommand CreatePlayerCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostPlayerRequest]) (PostPlayerResponse, error) {
		response, err := createPlayerCommand.Execute(
			ctx,
			cmd.CreatePlayerInput{
				Name: r.Body.Name,
			},
		)
		if err != nil {
			return PostPlayerResponse{}, err
		}

		return PostPlayerResponse{
			Id:   response.Id,
			Name: response.Name,
		}, nil
	}

	return localendpoint.HandlerConfig[PostPlayerRequest, PostPlayerResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/player", localendpoint.Tenant)),
		Method:  localendpoint.POST,
		Handler: handler,
	}
}
