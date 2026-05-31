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
	Attributes []GetAttributeByIdResponse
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
					func(output query.GetAttributeByIdOutput) GetAttributeByIdResponse {
						return GetAttributeOutputToGetAttributeResponse(output)
					},
				),
			}, nil
		},
	}
}

func GetAttributeOutputToGetAttributeResponse(response query.GetAttributeByIdOutput) GetAttributeByIdResponse {
	return GetAttributeByIdResponse{
		Id:   response.Id,
		Name: response.Name,
		Options: localslice.Map(
			response.Options,
			func(option query.GetAttributeOptionOutput) GetAttributeByIdOptionResponse {
				return GetAttributeByIdOptionResponse{
					Id:        option.Id,
					Name:      option.Name,
					Ordering:  option.Ordering,
					IsDefault: option.IsDefault,
				}
			},
		),
	}
}
