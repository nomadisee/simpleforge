package health

import (
	"context"
	"simpleforge/locallib/lendpoint"
)

type ServiceResponse struct {
	Status string `json:"status" example:"ok"`
}

func NewGetServiceHealth() lendpoint.Config {
	return lendpoint.HandlerConfig[any, ServiceResponse]{
		Path:   "/health",
		Method: lendpoint.GET,
		Codec:  lendpoint.JSON,
		Handler: func(ctx context.Context, request lendpoint.Request[any]) (ServiceResponse, error) {
			return ServiceResponse{
				Status: "ok",
			}, nil
		},
	}
}
