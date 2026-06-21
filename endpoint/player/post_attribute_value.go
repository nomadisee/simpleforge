package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/lendpoint"

	"github.com/google/uuid"
)

type UpsertAttributeValueCommand interface {
	Execute(ctx context.Context, input cmd.UpsertAttributeValueInput) (cmd.UpsertAttributeValueOutput, error)
}

type PostAttributeValueRequest struct {
	AttributeName string `json:"attribute_name" example:"rank"`
	OptionName    string `json:"option_name" example:"gold"`
}

type PostAttributeValueResponse struct {
	AttributeName string `json:"attribute_name" example:"rank"`
	OptionName    string `json:"option_name" example:"gold"`
}

func NewPostAttributeValue(createAttributeValueCommand UpsertAttributeValueCommand) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[PostAttributeValueRequest]) (PostAttributeValueResponse, error) {
		response, err := createAttributeValueCommand.Execute(
			ctx,
			cmd.UpsertAttributeValueInput{
				PlayerId:      lendpoint.MustPathVariable[uuid.UUID](r.Params(), lendpoint.PlayerId),
				AttributeName: r.Body.AttributeName,
				OptionName:    r.Body.OptionName,
			},
		)
		if err != nil {
			return PostAttributeValueResponse{}, err
		}

		return PostAttributeValueResponse{
			AttributeName: response.AttributeName,
			OptionName:    response.OptionName,
		}, nil
	}

	return lendpoint.HandlerConfig[PostAttributeValueRequest, PostAttributeValueResponse]{
		Path:    lendpoint.Path(fmt.Sprintf("/tenant/{%s}/player/{%s}/attribute_value", lendpoint.Tenant, lendpoint.PlayerId)),
		Method:  lendpoint.POST,
		Handler: handler,
	}
}
