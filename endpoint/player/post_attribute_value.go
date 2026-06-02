package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/cmd"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type CreateAttributeValueCommand interface {
	Execute(ctx context.Context, input cmd.CreateAttributeValueInput) (cmd.CreateAttributeValueOutput, error)
}

type PostAttributeValueRequest struct {
	AttributeName string `json:"attribute_name"`
	OptionName    string `json:"option_name"`
}

type PostAttributeValueResponse struct {
	AttributeName string `json:"attribute_name"`
	OptionName    string `json:"option_name"`
}

func NewPostAttributeValue(createAttributeValueCommand CreateAttributeValueCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostAttributeValueRequest]) (PostAttributeValueResponse, error) {
		response, err := createAttributeValueCommand.Execute(
			ctx,
			cmd.CreateAttributeValueInput{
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
