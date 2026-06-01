package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type CreatePlayerStatEventCommand interface {
	Execute(ctx context.Context, input cmd.CreatePlayerStatEventInput) (cmd.CreatePlayerStatEventOutput, error)
}

type PostPlayerStatEventRequest struct {
	PlayerId uuid.UUID `json:"player_id"`
	StatName string    `json:"stat_name"`
	Value    float64   `json:"value"`
}

type PostPlayerStatEventResponse struct {
	Id       uuid.UUID `json:"id"`
	PlayerId uuid.UUID `json:"player_id"`
	StatName string    `json:"stat_name"`
	Value    float64   `json:"value"`
}

func NewPostPlayerStatEvent(createPlayerStatEventCommand CreatePlayerStatEventCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostPlayerStatEventRequest]) (PostPlayerStatEventResponse, error) {
		response, err := createPlayerStatEventCommand.Execute(
			ctx,
			cmd.CreatePlayerStatEventInput{
				PlayerId: r.Body.PlayerId,
				StatName: r.Body.StatName,
				Value:    r.Body.Value,
			},
		)
		if err != nil {
			return PostPlayerStatEventResponse{}, err
		}

		return PostPlayerStatEventResponse{
			Id:       response.Id,
			PlayerId: response.PlayerId,
			StatName: response.StatName,
			Value:    response.Value,
		}, nil
	}

	return localendpoint.HandlerConfig[PostPlayerStatEventRequest, PostPlayerStatEventResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/player_stat_event", localendpoint.Tenant)),
		Method:  localendpoint.POST,
		Handler: handler,
	}
}
