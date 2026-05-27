package health

import (
	"context"
	"simpleforge/libz/endpoint"
)

type ServiceResponse struct {
	Status string `json:"status"`
}

func NewGetServiceHealth() endpoint.Endpoint {
	return endpoint.NewEndpoint(
		endpoint.Config{
			Path:   "/health",
			Method: endpoint.GET,
			Codec:  endpoint.JSON,
		},
		func(ctx context.Context, request any) (ServiceResponse, error) {
			return ServiceResponse{
				Status: "ok",
			}, nil
		},
	)
}
