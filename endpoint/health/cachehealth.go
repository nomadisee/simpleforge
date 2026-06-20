package health

import (
	"context"
	"simpleforge/app/health/query"
	"simpleforge/locallib/localendpoint"
)

type CacheHealthQuery interface {
	Execute(ctx context.Context) (query.CacheHealthResponse, error)
}

type CacheResponse struct {
	Status string `json:"status" example:"ok"`
}

func NewGetCacheHealth(cacheHealthQuery CacheHealthQuery) localendpoint.Config {
	return localendpoint.HandlerConfig[any, CacheResponse]{
		Path:   "/cache_health",
		Method: localendpoint.GET,
		Handler: func(ctx context.Context, request localendpoint.Request[any]) (CacheResponse, error) {
			status, err := cacheHealthQuery.Execute(ctx)
			if err != nil {
				return CacheResponse{}, err
			}

			return CacheResponse{
				Status: status.Status,
			}, nil
		},
	}
}
