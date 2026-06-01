package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type CreateStatEventCommand interface {
	Execute(ctx context.Context, input cmd.CreateStatEventInput) (cmd.CreateStatEventOutput, error)
}

type PostStatEventRequest struct {
	StatName string  `json:"stat_name"`
	Value    float64 `json:"value"`
}

type PostStatEventResponse struct {
	Id       uuid.UUID `json:"id"`
	PlayerId uuid.UUID `json:"player_id"`
	StatName string    `json:"stat_name"`
	Value    float64   `json:"value"`
}

func NewPostStatEvent(createStatEventCommand CreateStatEventCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostStatEventRequest]) (PostStatEventResponse, error) {
		response, err := createStatEventCommand.Execute(
			ctx,
			cmd.CreateStatEventInput{
				PlayerId: localendpoint.MustPathVariable[uuid.UUID](r.Params(), localendpoint.PlayerId),
				StatName: r.Body.StatName,
				Value:    r.Body.Value,
			},
		)
		if err != nil {
			return PostStatEventResponse{}, err
		}

		return PostStatEventResponse{
			Id:       response.Id,
			PlayerId: response.PlayerId,
			StatName: response.StatName,
			Value:    response.Value,
		}, nil
	}

	return localendpoint.HandlerConfig[PostStatEventRequest, PostStatEventResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/player/{%s}/stat_event", localendpoint.Tenant, localendpoint.PlayerId)),
		Method:  localendpoint.POST,
		Handler: handler,
	}
}
