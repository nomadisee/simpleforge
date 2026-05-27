package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/cmd"
	"simpleforge/libz/endpoint"
	"simpleforge/libz/slicez"

	"github.com/google/uuid"
)

type CreateAttributeGroupCommand interface {
	Execute(ctx context.Context, input cmd.CreateAttributeGroupInput) (cmd.CreateAttributeGroupOutput, error)
}

type PostAttributeRequest struct {
	Name string
}

type PostAttributeGroupRequest struct {
	Name       string
	Attributes []PostAttributeRequest
}

type PostAttributeResponse struct {
	GroupId uuid.UUID
	Name    string
}
type PostAttributeGroupResponse struct {
	GroupId    uuid.UUID
	Name       string
	Attributes []PostAttributeResponse
}

func NewPostAttributeGroup(createAttributeGroupCommand CreateAttributeGroupCommand) endpoint.Endpoint {
	return endpoint.NewEndpoint(
		endpoint.Config{
			Path:   endpoint.Path(fmt.Sprintf("/tenant/{%s}/attribute_group", endpoint.Tenant)),
			Method: endpoint.POST,
		},
		func(ctx context.Context, request PostAttributeGroupRequest) (PostAttributeGroupResponse, error) {
			input := cmd.CreateAttributeGroupInput{
				Name: request.Name,
				Attributes: slicez.Map(request.Attributes, func(attribute PostAttributeRequest) cmd.CreateAttributeInput {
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
				GroupId: response.GroupId,
				Name:    response.Name,
				Attributes: slicez.Map(
					response.Attributes,
					func(attribute cmd.CreateAttributeOutput) PostAttributeResponse {
						return PostAttributeResponse{
							GroupId: attribute.AttributeId,
							Name:    attribute.Name,
						}
					},
				),
			}, nil
		},
	)
}
