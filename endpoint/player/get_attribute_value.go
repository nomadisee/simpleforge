package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/query"
	"simpleforge/locallib/localendpoint"

	"github.com/google/uuid"
)

type GetAttributeValueQuery interface {
	Execute(ctx context.Context, input query.GetAttributeValueInput) (query.GetAttributeValueOutput, error)
}

type GetAttributeValueResponse struct {
	PlayerId            uuid.UUID `json:"player_id" example:"018f3f7e-3c8e-7a4a-9d34-2b7f06e8c9aa"`
	AttributeName       string    `json:"attribute_name" example:"rank"`
	AttributeOptionName string    `json:"attribute_option_name" example:"gold"`
}

func NewGetAttributeValue(getAttributeValueQuery GetAttributeValueQuery) localendpoint.Config {
	handler := func(ctx context.Context, r localendpoint.Request[any]) (GetAttributeValueResponse, error) {
		response, err := getAttributeValueQuery.Execute(
			ctx,
			query.GetAttributeValueInput{
				PlayerId:      localendpoint.MustPathVariable[uuid.UUID](r.Params(), localendpoint.PlayerId),
				AttributeName: localendpoint.MustQueryParam[string](r.Params(), localendpoint.AttributeName),
			},
		)
		if err != nil {
			return GetAttributeValueResponse{}, err
		}

		return GetAttributeValueResponse{
			PlayerId:            response.PlayerId,
			AttributeName:       response.AttributeName,
			AttributeOptionName: response.AttributeOptionName,
		}, nil
	}

	return localendpoint.HandlerConfig[any, GetAttributeValueResponse]{
		Path: localendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}/attribute_value", localendpoint.Tenant, localendpoint.PlayerId),
		),
		Method:  localendpoint.GET,
		Handler: handler,
	}.WithQueryParams(
		localendpoint.AttributeName,
	)
}
