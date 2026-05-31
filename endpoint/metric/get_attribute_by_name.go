package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/query"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"

	"github.com/google/uuid"
)

type GetAttributeByIdQuery interface {
	Execute(ctx context.Context, input query.GetAttributeByIdInput) (query.GetAttributeByIdOutput, error)
}

type GetAttributeByIdRequest struct {
	Id uuid.UUID `json:"id"`
}

type GetAttributeByIdOptionResponse struct {
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Ordering  int       `json:"ordering"`
	IsDefault bool      `json:"is_default"`
}
type GetAttributeByIdResponse struct {
	Id      uuid.UUID                        `json:"id"`
	Name    string                           `json:"name"`
	Options []GetAttributeByIdOptionResponse `json:"options"`
}

func NewGetAttributeById(getAttributeQuery GetAttributeByIdQuery) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (GetAttributeByIdResponse, error) {
		name := localendpoint.MustQueryParam[string](r.Params(), localendpoint.AttributeName)

		response, err := getAttributeQuery.Execute(
			ctx,
			query.GetAttributeByIdInput{
				Name: name,
			},
		)
		if err != nil {
			return GetAttributeByIdResponse{}, err
		}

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
		}, nil
	}

	return localendpoint.HandlerConfig[any, GetAttributeByIdResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/attribute", localendpoint.Tenant),
		),
		Method:  localendpoint.GET,
		Handler: handler,
	}.WithQueryParams(
		localendpoint.AttributeName,
	)
}
