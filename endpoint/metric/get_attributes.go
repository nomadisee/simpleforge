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
	Attributes []GetAttributeByNameResponse `json:"attributes"`
}

func NewGetAttributes(getAttributesQuery GetAttributesQuery) localendpoint.Config {
	handler := func(ctx context.Context, _ localendpoint.Request[any]) (GetAttributesResponse, error) {
		response, err := getAttributesQuery.Execute(ctx)
		if err != nil {
			return GetAttributesResponse{}, err
		}

		return GetAttributesResponse{
			Attributes: localslice.Map(
				response.Attributes,
				func(output query.GetAttributeByNameOutput) GetAttributeByNameResponse {
					return GetAttributeOutputToGetAttributeResponse(output)
				},
			),
		}, nil
	}

	return localendpoint.HandlerConfig[any, GetAttributesResponse]{
		Path:    localendpoint.Path(fmt.Sprintf("/tenant/{%s}/attributes", localendpoint.Tenant)),
		Method:  localendpoint.GET,
		Handler: handler,
	}
}

func GetAttributeOutputToGetAttributeResponse(response query.GetAttributeByNameOutput) GetAttributeByNameResponse {
	return GetAttributeByNameResponse{
		Id:   response.Id,
		Name: response.Name,
		Options: localslice.Map(
			response.Options,
			func(option query.GetAttributeByNameOptionOutput) GetAttributeByIdOptionResponse {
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
