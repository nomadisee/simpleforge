package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/query"
	"simpleforge/locallib/lendpoint"
	"simpleforge/locallib/lslice"

	"github.com/google/uuid"
)

type GetAttributeValuesQuery interface {
	Execute(ctx context.Context, input query.GetAttributeValuesInput) (query.GetAttributeValuesOutput, error)
}

type GetAttributeValuesResponse struct {
	PlayerId        uuid.UUID                         `json:"player_id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	AttributeValues []GetAttributeValuesValueResponse `json:"attribute_values"`
}

type GetAttributeValuesValueResponse struct {
	AttributeName       string `json:"attribute_name" example:"rank"`
	AttributeOptionName string `json:"attribute_option_name" example:"gold"`
}

func NewGetAttributeValues(getAttributeValuesQuery GetAttributeValuesQuery) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (GetAttributeValuesResponse, error) {
		response, err := getAttributeValuesQuery.Execute(
			ctx,
			query.GetAttributeValuesInput{
				PlayerId: lendpoint.MustPathVariable[uuid.UUID](r.Params(), lendpoint.PlayerId),
			},
		)
		if err != nil {
			return GetAttributeValuesResponse{}, err
		}

		return GetAttributeValuesResponse{
			PlayerId: response.PlayerId,
			AttributeValues: lslice.Map(response.AttributeValues, func(attributeValue query.GetAttributeValueOutput) GetAttributeValuesValueResponse {
				return GetAttributeValuesValueResponse{
					AttributeName:       attributeValue.AttributeName,
					AttributeOptionName: attributeValue.AttributeOptionName,
				}
			}),
		}, nil
	}

	return lendpoint.HandlerConfig[any, GetAttributeValuesResponse]{
		Path: lendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}/attribute_values", lendpoint.Tenant, lendpoint.PlayerId),
		),
		Method:  lendpoint.GET,
		Handler: handler,
	}
}
