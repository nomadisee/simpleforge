package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/cmd"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type UpsertAttributeCommand interface {
	Execute(ctx context.Context, input cmd.UpsertAttributeInput) (cmd.UpsertAttributeOutput, error)
}

type PostAttributeOptionRequest struct {
	Name     string `json:"name" example:"gold"`
	Ordering int    `json:"ordering" example:"1"`
}

type PostAttributeRequest struct {
	Name    string                       `json:"name" example:"rank"`
	Options []PostAttributeOptionRequest `json:"options"`
}

type PostAttributeOptionResponse struct {
	Id       uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name     string    `json:"name" example:"gold"`
	Ordering int       `json:"ordering" example:"1"`
}
type PostAttributeResponse struct {
	Id      uuid.UUID                     `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name    string                        `json:"name" example:"rank"`
	Options []PostAttributeOptionResponse `json:"options"`
}

func NewPostAttribute(UpsertAttributeCommand UpsertAttributeCommand) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[PostAttributeRequest]) (PostAttributeResponse, error) {
		input := cmd.UpsertAttributeInput{
			Name: r.Body.Name,
			Options: localslice.Map(r.Body.Options, func(attribute PostAttributeOptionRequest) cmd.UpsertAttributeOptionInput {
				return cmd.UpsertAttributeOptionInput{
					Name:     attribute.Name,
					Ordering: attribute.Ordering,
				}
			}),
		}

		response, err := UpsertAttributeCommand.Execute(ctx, input)
		if err != nil {
			return PostAttributeResponse{}, err
		}

		return PostAttributeResponse{
			Id:   response.Id,
			Name: response.Name,
			Options: localslice.Map(
				response.Options,
				func(option cmd.UpsertAttributeOptionOutput) PostAttributeOptionResponse {
					return PostAttributeOptionResponse{
						Id:       option.OptionId,
						Name:     option.Name,
						Ordering: option.Ordering,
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
