package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/query"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type GetAttributeGroupQuery interface {
	Execute(ctx context.Context, input query.GetAttributeGroupInput) (query.GetAttributeGroupOutput, error)
}

type GetAttributeGroupRequest struct {
	Id uuid.UUID `json:"id"`
}

type GetAttributeResponse struct {
	Id   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}
type GetAttributeGroupResponse struct {
	Id         uuid.UUID              `json:"id"`
	Name       string                 `json:"name"`
	Attributes []GetAttributeResponse `json:"attributes"`
}

func NewGetAttributeGroup(createAttributeGroupQuery GetAttributeGroupQuery) localendpoint.Config {
	return localendpoint.HandlerConfig[GetAttributeGroupRequest, GetAttributeGroupResponse]{
		Path:   localendpoint.Path(fmt.Sprintf("/tenant/{%s}/attribute_group", localendpoint.Tenant)),
		Method: localendpoint.GET,
		Handler: func(ctx context.Context, request GetAttributeGroupRequest) (GetAttributeGroupResponse, error) {
			response, err := createAttributeGroupQuery.Execute(
				ctx,
				query.GetAttributeGroupInput{
					Id: request.Id,
				},
			)
			if err != nil {
				return GetAttributeGroupResponse{}, err
			}

			return GetAttributeGroupResponse{
				Id:   response.Id,
				Name: response.Name,
				Attributes: localslice.Map(
					response.Attributes,
					func(attribute query.GetAttributeOutput) GetAttributeResponse {
						return GetAttributeResponse{
							Id:   attribute.Id,
							Name: attribute.Name,
						}
					},
				),
			}, nil
		},
	}
}
