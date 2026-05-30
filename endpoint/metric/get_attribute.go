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

type GetAttributeQuery interface {
	Execute(ctx context.Context, input query.GetAttributeInput) (query.GetAttributeOutput, error)
}

type GetAttributeRequest struct {
	Id uuid.UUID `json:"id"`
}

type GetAttributeOptionResponse struct {
	Id        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Ordering  int       `json:"ordering"`
	IsDefault bool      `json:"is_default"`
}
type GetAttributeResponse struct {
	Id      uuid.UUID                    `json:"id"`
	Name    string                       `json:"name"`
	Options []GetAttributeOptionResponse `json:"options"`
}

func NewGetAttribute(getAttributeQuery GetAttributeQuery) localendpoint.Config {
	return localendpoint.HandlerConfig[*http.Request, GetAttributeResponse]{
		Path:   localendpoint.Path(fmt.Sprintf("/tenant/{%s}/attribute/{%s}", localendpoint.Tenant, localendpoint.AttributeId)),
		Method: localendpoint.GET,
		Handler: func(ctx context.Context, request *http.Request) (GetAttributeResponse, error) {
			uuid, err := localendpoint.PathVariable(request, localendpoint.AttributeId, localendpoint.UuidDecoder)
			if err != nil {
				return GetAttributeResponse{}, err
			}

			response, err := getAttributeQuery.Execute(
				ctx,
				query.GetAttributeInput{
					Id: uuid,
				},
			)
			if err != nil {
				return GetAttributeResponse{}, err
			}

			return GetAttributeResponse{
				Id:   response.Id,
				Name: response.Name,
				Options: localslice.Map(
					response.Options,
					func(option query.GetAttributeOptionOutput) GetAttributeOptionResponse {
						return GetAttributeOptionResponse{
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
