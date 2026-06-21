package health

import (
	"context"
	"simpleforge/app/health/query"
	"simpleforge/locallib/lendpoint"
)

type CacheHealthQuery interface {
	Execute(ctx context.Context) (query.CacheHealthResponse, error)
}

type CacheResponse struct {
	Status string `json:"status" example:"ok"`
}

func NewGetCacheHealth(cacheHealthQuery CacheHealthQuery) lendpoint.Config {
	return lendpoint.HandlerConfig[any, CacheResponse]{
		Path:   "/cache_health",
		Method: lendpoint.GET,
		Handler: func(ctx context.Context, request lendpoint.Request[any]) (CacheResponse, error) {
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
