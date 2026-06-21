package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/lendpoint"

	"github.com/google/uuid"
)

type DeleteAttributeValueCommand interface {
	Execute(ctx context.Context, input cmd.DeleteAttributeValueInput) (cmd.DeleteAttributeValueOutput, error)
}

type DeleteAttributeValueResponse struct {
	PlayerId      uuid.UUID `json:"player_id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	AttributeName string    `json:"attribute_name" example:"rank"`
}

func NewDeleteAttributeValue(deleteAttributeValueCommand DeleteAttributeValueCommand) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (DeleteAttributeValueResponse, error) {
		response, err := deleteAttributeValueCommand.Execute(
			ctx,
			cmd.DeleteAttributeValueInput{
				PlayerId:      lendpoint.MustPathVariable[uuid.UUID](r.Params(), lendpoint.PlayerId),
				AttributeName: lendpoint.MustQueryParam[string](r.Params(), lendpoint.AttributeName),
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

	return lendpoint.HandlerConfig[any, DeleteAttributeValueResponse]{
		Path: lendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}/attribute_value", lendpoint.Tenant, lendpoint.PlayerId),
		),
		Method:  lendpoint.DELETE,
		Handler: handler,
	}.WithQueryParams(lendpoint.AttributeName)
}
