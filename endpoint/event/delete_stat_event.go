package event

import (
	"context"
	"fmt"
	"simpleforge/app/event/cmd"
	"simpleforge/locallib/lendpoint"

	"github.com/google/uuid"
)

const statEventId = "stat_event_id"

type DeleteStatEventCommand interface {
	Execute(ctx context.Context, input cmd.DeleteStatEventInput) (cmd.DeleteStatEventOutput, error)
}

type DeleteStatEventResponse struct {
	Id uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
}

func NewDeleteStatEvent(deleteStatEventCommand DeleteStatEventCommand) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (DeleteStatEventResponse, error) {
		response, err := deleteStatEventCommand.Execute(
			ctx,
			cmd.DeleteStatEventInput{
				Id: lendpoint.MustQueryParam[uuid.UUID](r.Params(), statEventId),
			},
		)
		if err != nil {
			return DeleteStatEventResponse{}, err
		}

		return DeleteStatEventResponse{
			Id: response.Id,
		}, nil
	}

	return lendpoint.HandlerConfig[any, DeleteStatEventResponse]{
		Path:    lendpoint.Path(fmt.Sprintf("/tenant/{%s}/stat_event", lendpoint.Tenant)),
		Method:  lendpoint.DELETE,
		Handler: handler,
	}.WithQueryParams(statEventId)
}
