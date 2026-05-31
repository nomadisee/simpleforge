package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/cmd"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type CreateAttributeCommand interface {
	Execute(ctx context.Context, input cmd.CreateAttributeInput) (cmd.CreateAttributeOutput, error)
}

type PostAttributeOptionRequest struct {
	Name      string `json:"name"`
	Ordering  int    `json:"ordering"`
	IsDefault bool   `json:"is_default"`
}

type PostAttributeRequest struct {
	Name    string                       `json:"name"`
	Options []PostAttributeOptionRequest `json:"options"`
}

type PostAttributeOptionResponse struct {
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Ordering  int       `json:"ordering"`
	IsDefault bool      `json:"is_default"`
}
type PostAttributeResponse struct {
	Id      uuid.UUID                     `json:"id"`
	Name    string                        `json:"name"`
	Options []PostAttributeOptionResponse `json:"options"`
}

func NewPostAttribute(createAttributeCommand CreateAttributeCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostAttributeRequest]) (PostAttributeResponse, error) {
		input := cmd.CreateAttributeInput{
			Name: r.Body.Name,
			Options: localslice.Map(r.Body.Options, func(attribute PostAttributeOptionRequest) cmd.CreateAttributeOptionInput {
				return cmd.CreateAttributeOptionInput{
					Name:      attribute.Name,
					IsDefault: attribute.IsDefault,
					Ordering:  attribute.Ordering,
				}
			}),
		}

		response, err := createAttributeCommand.Execute(ctx, input)
		if err != nil {
			return PostAttributeResponse{}, err
		}

		return PostAttributeResponse{
			Id:   response.Id,
			Name: response.Name,
			Options: localslice.Map(
				response.Options,
				func(option cmd.CreateAttributeOptionOutput) PostAttributeOptionResponse {
					return PostAttributeOptionResponse{
						Id:        option.OptionId,
						Name:      option.Name,
						Ordering:  option.Ordering,
						IsDefault: option.IsDefault,
					}
				},
			),
		}, nil
	}

	return localendpoint.HandlerConfig[PostAttributeRequest, PostAttributeResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/attribute", localendpoint.Tenant)),
		Method:  localendpoint.POST,
		Handler: handler,
	}
}
