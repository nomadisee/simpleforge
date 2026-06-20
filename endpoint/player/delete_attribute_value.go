package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type DeleteAttributeValueCommand interface {
	Execute(ctx context.Context, input cmd.DeleteAttributeValueInput) (cmd.DeleteAttributeValueOutput, error)
}

type DeleteAttributeValueResponse struct {
	PlayerId      uuid.UUID `json:"player_id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	AttributeName string    `json:"attribute_name" example:"rank"`
}

func NewDeleteAttributeValue(deleteAttributeValueCommand DeleteAttributeValueCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (DeleteAttributeValueResponse, error) {
		response, err := deleteAttributeValueCommand.Execute(
			ctx,
			cmd.DeleteAttributeValueInput{
				PlayerId:      localendpoint.MustPathVariable[uuid.UUID](r.Params(), localendpoint.PlayerId),
				AttributeName: localendpoint.MustQueryParam[string](r.Params(), localendpoint.AttributeName),
			},
		)
		if err != nil {
			return DeleteAttributeValueResponse{}, err
		}

		return DeleteAttributeValueResponse{
			PlayerId:      response.PlayerId,
			AttributeName: response.AttributeName,
		}, nil
	}

	return localendpoint.HandlerConfig[any, DeleteAttributeValueResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}/attribute_value", localendpoint.Tenant, localendpoint.PlayerId),
		),
		Method:  localendpoint.DELETE,
		Handler: handler,
	}.WithQueryParams(localendpoint.AttributeName)
}
