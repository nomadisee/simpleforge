package player

import (
	"context"
	"fmt"
	"simpleforge/app/player/query"
	"simpleforge/locallib/lendpoint"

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

func NewGetAttributeValue(getAttributeValueQuery GetAttributeValueQuery) lendpoint.Config {
	handler := func(ctx context.Context, r lendpoint.Request[any]) (GetAttributeValueResponse, error) {
		response, err := getAttributeValueQuery.Execute(
			ctx,
			query.GetAttributeValueInput{
				PlayerId:      lendpoint.MustPathVariable[uuid.UUID](r.Params(), lendpoint.PlayerId),
				AttributeName: lendpoint.MustQueryParam[string](r.Params(), lendpoint.AttributeName),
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

	return lendpoint.HandlerConfig[any, GetAttributeValueResponse]{
		Path: lendpoint.Path(
			fmt.Sprintf("/tenant/{%s}/player/{%s}/attribute_value", lendpoint.Tenant, lendpoint.PlayerId),
		),
		Method:  lendpoint.GET,
		Handler: handler,
	}.WithQueryParams(
		lendpoint.AttributeName,
	)
}
