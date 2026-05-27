package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/cmd"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type CreateAttributeGroupCommand interface {
	Execute(ctx context.Context, input cmd.CreateAttributeGroupInput) (cmd.CreateAttributeGroupOutput, error)
}

type PostAttributeRequest struct {
	Name string `json:"name"`
}

type PostAttributeGroupRequest struct {
	Name       string                 `json:"name"`
	Attributes []PostAttributeRequest `json:"attributes"`
}

type PostAttributeResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
type PostAttributeGroupResponse struct {
	Id         uuid.UUID               `json:"id"`
	Name       string                  `json:"name"`
	Attributes []PostAttributeResponse `json:"attributes"`
}

func NewPostAttributeGroup(createAttributeGroupCommand CreateAttributeGroupCommand) localendpoint.Config {
	return localendpoint.HandlerConfig[PostAttributeGroupRequest, PostAttributeGroupResponse]{
		Path:   localendpoint.Path(fmt.Sprintf("/tenant/{%s}/attribute_group", localendpoint.Tenant)),
		Method: localendpoint.POST,
		Handler: func(ctx context.Context, request PostAttributeGroupRequest) (PostAttributeGroupResponse, error) {
			input := cmd.CreateAttributeGroupInput{
				Name: request.Name,
				Attributes: localslice.Map(request.Attributes, func(attribute PostAttributeRequest) cmd.CreateAttributeInput {
					return cmd.CreateAttributeInput{
						Name: attribute.Name,
					}
				}),
			}

			response, err := createAttributeGroupCommand.Execute(ctx, input)
			if err != nil {
				return PostAttributeGroupResponse{}, err
			}

			return PostAttributeGroupResponse{
				Id:   response.GroupId,
				Name: response.Name,
				Attributes: localslice.Map(
					response.Attributes,
					func(attribute cmd.CreateAttributeOutput) PostAttributeResponse {
						return PostAttributeResponse{
							Id:   attribute.AttributeId,
							Name: attribute.Name,
						}
					},
				),
			}, nil
		},
	}
}
