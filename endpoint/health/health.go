package health

import (
	"context"
	"simpleforge/locallib/localendpoint"
)

type ServiceResponse struct {
	Status string `json:"status" example:"ok"`
}

func NewGetServiceHealth() localendpoint.Config {
	return localendpoint.HandlerConfig[any, ServiceResponse]{
		Path:   "/health",
		Method: localendpoint.GET,
		Codec:  localendpoint.JSON,
		Handler: func(ctx context.Context, request localendpoint.Request[any]) (ServiceResponse, error) {
			return ServiceResponse{
				Status: "ok",
			}, nil
		},
	}
}
