package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/cmd"
	"simpleforge/locallib/lendpoint"

	"github.com/google/uuid"
)

type DeleteAttributeCommand interface {
	Execute(ctx context.Context, input cmd.DeleteAttributeInput) (cmd.DeleteAttributeOutput, error)
}

type DeleteAttributeResponse struct {
	Id   uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name string    `json:"name" example:"rank"`
}

func NewDeleteAttribute(deleteAttributeCommand DeleteAttributeCommand) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (DeleteAttributeResponse, error) {
		response, err := deleteAttributeCommand.Execute(
			ctx,
			cmd.DeleteAttributeInput{
				Name: lendpoint.MustQueryParam[string](r.Params(), lendpoint.AttributeName),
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

	return lendpoint.HandlerConfig[any, DeleteAttributeResponse]{
		Path:    lendpoint.Path(fmt.Sprintf("/tenant/{%s}/attribute", lendpoint.Tenant)),
		Method:  lendpoint.DELETE,
		Handler: handler,
	}.WithQueryParams(lendpoint.AttributeName)
}
