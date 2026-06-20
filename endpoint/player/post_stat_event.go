package player

import (
	"context"
	"fmt"
	"simpleforge/app/event/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type CreateStatEventCommand interface {
	Execute(ctx context.Context, input cmd.CreateStatEventInput) (cmd.CreateStatEventOutput, error)
}

type PostStatEventRequest struct {
	StatName string  `json:"stat_name" example:"points"`
	Value    float64 `json:"value" example:"25"`
}

type PostStatEventResponse struct {
	Id       uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	PlayerId uuid.UUID `json:"player_id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	StatName string    `json:"stat_name" example:"points"`
	Value    float64   `json:"value" example:"25"`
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
