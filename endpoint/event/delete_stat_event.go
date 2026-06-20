package event

import (
	"context"
	"fmt"
	"simpleforge/app/event/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

const statEventId = "stat_event_id"

type DeleteStatEventCommand interface {
	Execute(ctx context.Context, input cmd.DeleteStatEventInput) (cmd.DeleteStatEventOutput, error)
}

type DeleteStatEventResponse struct {
	Id uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
}

func NewDeleteStatEvent(deleteStatEventCommand DeleteStatEventCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (DeleteStatEventResponse, error) {
		response, err := deleteStatEventCommand.Execute(
			ctx,
			cmd.DeleteStatEventInput{
				Id: localendpoint.MustQueryParam[uuid.UUID](r.Params(), statEventId),
			},
		)
		if err != nil {
			return DeleteStatEventResponse{}, err
		}

		return DeleteStatEventResponse{
			Id: response.Id,
		}, nil
	}

	return localendpoint.HandlerConfig[any, DeleteStatEventResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/stat_event", localendpoint.Tenant)),
		Method:  localendpoint.DELETE,
		Handler: handler,
	}.WithQueryParams(statEventId)
}
