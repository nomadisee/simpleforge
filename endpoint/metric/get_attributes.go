package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/query"
	"simpleforge/locallib/lendpoint"
	"simpleforge/locallib/lslice"
)

type GetAttributesQuery interface {
	Execute(ctx context.Context) (query.GetAttributesOutput, error)
}

type GetAttributesResponse struct {
	Attributes []GetAttributeByNameResponse `json:"attributes"`
}

func NewGetAttributes(getAttributesQuery GetAttributesQuery) lendpoint.Config {
	handler := func(ctx context.Context, _ lendpoint.Request[any]) (GetAttributesResponse, error) {
		response, err := getAttributesQuery.Execute(ctx)
		if err != nil {
			return GetAttributesResponse{}, err
		}

		return GetAttributesResponse{
			Attributes: lslice.Map(
				response.Attributes,
				func(output query.GetAttributeByNameOutput) GetAttributeByNameResponse {
					return GetAttributeOutputToGetAttributeResponse(output)
				},
			),
		}, nil
	}

	return lendpoint.HandlerConfig[any, GetAttributesResponse]{
		Path:    lendpoint.Path(fmt.Sprintf("/tenant/{%s}/attributes", lendpoint.Tenant)),
		Method:  lendpoint.GET,
		Handler: handler,
	}
}

func GetAttributeOutputToGetAttributeResponse(response query.GetAttributeByNameOutput) GetAttributeByNameResponse {
	return GetAttributeByNameResponse{
		Id:   response.Id,
		Name: response.Name,
		Options: lslice.Map(
			response.Options,
			func(option query.GetAttributeByNameOptionOutput) GetAttributeByIdOptionResponse {
				return GetAttributeByIdOptionResponse{
					Id:       option.Id,
					Name:     option.Name,
					Ordering: option.Ordering,
				}
			},
		),
	}
}
