package player

import (
	"context"
	"fmt"
	"simpleforge/app/event/cmd"
	"simpleforge/locallib/lendpoint"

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

func NewPostStatEvent(createStatEventCommand CreateStatEventCommand) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[PostStatEventRequest]) (PostStatEventResponse, error) {
		response, err := createStatEventCommand.Execute(
			ctx,
			cmd.CreateStatEventInput{
				PlayerId: lendpoint.MustPathVariable[uuid.UUID](r.Params(), lendpoint.PlayerId),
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

	return lendpoint.HandlerConfig[PostStatEventRequest, PostStatEventResponse]{
		Path:    lendpoint.Path(fmt.Sprintf("/tenant/{%s}/player/{%s}/stat_event", lendpoint.Tenant, lendpoint.PlayerId)),
		Method:  lendpoint.POST,
		Handler: handler,
	}
}
