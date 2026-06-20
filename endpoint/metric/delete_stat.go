package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type DeleteStatCommand interface {
	Execute(ctx context.Context, input cmd.DeleteStatInput) (cmd.DeleteStatOutput, error)
}

type DeleteStatResponse struct {
	Id   uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name string    `json:"name" example:"points"`
}

func NewDeleteStat(deleteStatCommand DeleteStatCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (DeleteStatResponse, error) {
		response, err := deleteStatCommand.Execute(
			ctx,
			cmd.DeleteStatInput{
				Name: localendpoint.MustQueryParam[string](r.Params(), localendpoint.StatName),
			},
		)
		if err != nil {
			return DeleteStatResponse{}, err
		}

		return DeleteStatResponse{
			Id:   response.Id,
			Name: response.Name,
		}, nil
	}

	return localendpoint.HandlerConfig[any, DeleteStatResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/stat", localendpoint.Tenant)),
		Method:  localendpoint.DELETE,
		Handler: handler,
	}.WithQueryParams(localendpoint.StatName)
}
