package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/query"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"
)

type GetAttributeGroupsQuery interface {
	Execute(ctx context.Context) (query.GetAttributeGroupsOutput, error)
}

type GetAttributeGroupsResponse struct {
	AttributeGroups []GetAttributeGroupResponse
}

func NewGetAttributeGroups(getAttributeGroupsQuery GetAttributeGroupsQuery) localendpoint.Config {
	return localendpoint.HandlerConfig[any, GetAttributeGroupsResponse]{
		Path:   localendpoint.Path(fmt.Sprintf("/tenant/{%s}/attribute_groups", localendpoint.Tenant)),
		Method: localendpoint.GET,
		Handler: func(ctx context.Context, _ any) (GetAttributeGroupsResponse, error) {
			response, err := getAttributeGroupsQuery.Execute(ctx)
			if err != nil {
				return GetAttributeGroupsResponse{}, err
			}

			return GetAttributeGroupsResponse{
				AttributeGroups: localslice.Map(
					response.AttributeGroups,
					func(output query.GetAttributeGroupOutput) GetAttributeGroupResponse {
						return GetAttributeGroupOutputToGetAttributeGroupResponse(output)
					},
				),
			}, nil
		},
	}
}

func GetAttributeGroupOutputToGetAttributeGroupResponse(response query.GetAttributeGroupOutput) GetAttributeGroupResponse {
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
	}
}
