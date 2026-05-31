package metric

import (
	"context"
	"fmt"
	"net/http"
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
	return localendpoint.HandlerConfig[*http.Request, GetAttributeByIdResponse]{
		Path:   localendpoint.Path(fmt.Sprintf("/tenant/{%s}/attribute/{%s}", localendpoint.Tenant, localendpoint.AttributeId)),
		Method: localendpoint.GET,
		Handler: func(ctx context.Context, r *http.Request) (GetAttributeByIdResponse, error) {
			uuid, err := localendpoint.PathVariable(r, localendpoint.AttributeId, localendpoint.UuidDecoder)
			if err != nil {
				return GetAttributeByIdResponse{}, err
			}

			response, err := getAttributeQuery.Execute(
				ctx,
				query.GetAttributeByIdInput{
					Id: uuid,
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
		},
	}
}
