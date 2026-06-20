package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type DeleteAttributeCommand interface {
	Execute(ctx context.Context, input cmd.DeleteAttributeInput) (cmd.DeleteAttributeOutput, error)
}

type DeleteAttributeResponse struct {
	Id   uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name string    `json:"name" example:"rank"`
}

func NewDeleteAttribute(deleteAttributeCommand DeleteAttributeCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (DeleteAttributeResponse, error) {
		response, err := deleteAttributeCommand.Execute(
			ctx,
			cmd.DeleteAttributeInput{
				Name: localendpoint.MustQueryParam[string](r.Params(), localendpoint.AttributeName),
			},
		)
		if err != nil {
			return DeleteAttributeResponse{}, err
		}

		return DeleteAttributeResponse{
			Id:   response.Id,
			Name: response.Name,
		}, nil
	}

	return localendpoint.HandlerConfig[any, DeleteAttributeResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/attribute", localendpoint.Tenant)),
		Method:  localendpoint.DELETE,
		Handler: handler,
	}.WithQueryParams(localendpoint.AttributeName)
}
