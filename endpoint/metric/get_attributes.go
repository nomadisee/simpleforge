package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/query"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"
)

type GetAttributesQuery interface {
	Execute(ctx context.Context) (query.GetAttributesOutput, error)
}

type GetAttributesResponse struct {
	Attributes []GetAttributeResponse
}

func NewGetAttributes(getAttributesQuery GetAttributesQuery) localendpoint.Config {
	return localendpoint.HandlerConfig[any, GetAttributesResponse]{
		Path:   localendpoint.Path(fmt.Sprintf("/tenant/{%s}/attributes", localendpoint.Tenant)),
		Method: localendpoint.GET,
		Handler: func(ctx context.Context, _ any) (GetAttributesResponse, error) {
			response, err := getAttributesQuery.Execute(ctx)
			if err != nil {
				return GetAttributesResponse{}, err
			}

			return GetAttributesResponse{
				Attributes: localslice.Map(
					response.Attributes,
					func(output query.GetAttributeOutput) GetAttributeResponse {
						return GetAttributeOutputToGetAttributeResponse(output)
					},
				),
			}, nil
		},
	}
}

func GetAttributeOutputToGetAttributeResponse(response query.GetAttributeOutput) GetAttributeResponse {
	return GetAttributeResponse{
		Id:   response.Id,
		Name: response.Name,
		Options: localslice.Map(
			response.Options,
			func(option query.GetAttributeOptionOutput) GetAttributeOptionResponse {
				return GetAttributeOptionResponse{
					Id:        option.Id,
					Name:      option.Name,
					Ordering:  option.Ordering,
					IsDefault: option.IsDefault,
				}
			},
		),
	}
}
