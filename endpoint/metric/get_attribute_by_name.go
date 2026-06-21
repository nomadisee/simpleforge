package metric

import (
	"context"
	"fmt"
	"simpleforge/app/metric/query"
	"simpleforge/locallib/lendpoint"
	"simpleforge/locallib/lslice"

	"github.com/google/uuid"
)

type GetAttributeByNameQuery interface {
	Execute(ctx context.Context, input query.GetAttributeByNameInput) (query.GetAttributeByNameOutput, error)
}

type GetAttributeByIdOptionResponse struct {
	Id       uuid.UUID `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name     string    `json:"name" example:"gold"`
	Ordering int       `json:"ordering" example:"1"`
}
type GetAttributeByNameResponse struct {
	Id      uuid.UUID                        `json:"id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	Name    string                           `json:"name" example:"rank"`
	Options []GetAttributeByIdOptionResponse `json:"options"`
}

func NewGetAttributeByName(getAttributeQuery GetAttributeByNameQuery) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (GetAttributeByNameResponse, error) {
		name := lendpoint.MustQueryParam[string](r.Params(), lendpoint.AttributeName)

		response, err := getAttributeQuery.Execute(
			ctx,
			query.GetAttributeByNameInput{
				Name: name,
			},
		)
		if err != nil {
			return GetAttributeByNameResponse{}, err
		}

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
		}, nil
	}

	return lendpoint.HandlerConfig[any, GetAttributeByNameResponse]{
		Path: lendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/attribute", lendpoint.Tenant),
		),
		Method:  lendpoint.GET,
		Handler: handler,
	}.WithQueryParams(
		lendpoint.AttributeName,
	)
}
