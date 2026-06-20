package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/query"
	"simpleforge/locallib/localendpoint"
	"simpleforge/locallib/localslice"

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

func NewGetAttributeValues(getAttributeValuesQuery GetAttributeValuesQuery) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (GetAttributeValuesResponse, error) {
		response, err := getAttributeValuesQuery.Execute(
			ctx,
			query.GetAttributeValuesInput{
				PlayerId: localendpoint.MustPathVariable[uuid.UUID](r.Params(), localendpoint.PlayerId),
			},
		)
		if err != nil {
			return GetAttributeValuesResponse{}, err
		}

		return GetAttributeValuesResponse{
			PlayerId: response.PlayerId,
			AttributeValues: localslice.Map(response.AttributeValues, func(attributeValue query.GetAttributeValueOutput) GetAttributeValuesValueResponse {
				return GetAttributeValuesValueResponse{
					AttributeName:       attributeValue.AttributeName,
					AttributeOptionName: attributeValue.AttributeOptionName,
				}
			}),
		}, nil
	}

	return localendpoint.HandlerConfig[any, GetAttributeValuesResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}/attribute_values", localendpoint.Tenant, localendpoint.PlayerId),
		),
		Method:  localendpoint.GET,
		Handler: handler,
	}
}
