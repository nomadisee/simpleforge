package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/localendpoint"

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

func NewPostAttributeValue(createAttributeValueCommand UpsertAttributeValueCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostAttributeValueRequest]) (PostAttributeValueResponse, error) {
		response, err := createAttributeValueCommand.Execute(
			ctx,
			cmd.UpsertAttributeValueInput{
				PlayerId:      localendpoint.MustPathVariable[uuid.UUID](r.Params(), localendpoint.PlayerId),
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

	return localendpoint.HandlerConfig[PostAttributeValueRequest, PostAttributeValueResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/player/{%s}/attribute_value", localendpoint.Tenant, localendpoint.PlayerId)),
		Method:  localendpoint.POST,
		Handler: handler,
	}
}
