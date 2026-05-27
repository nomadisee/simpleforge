package health

import (
	"context"
	"simpleforge/app/health/query"
	"simpleforge/libz/endpoint"
)

type CacheHealthQuery interface {
	Execute(ctx context.Context) (query.CacheHealthResponse, error)
}

type CacheResponse struct {
	Status string `json:"status"`
}

func NewGetCacheHealth(cacheHealthQuery CacheHealthQuery) endpoint.Endpoint {
	return endpoint.NewEndpoint(
		endpoint.Config{
			Path:   "/cache_health",
			Method: endpoint.GET,
		},
		func(ctx context.Context, request any) (CacheResponse, error) {
			status, err := cacheHealthQuery.Execute(ctx)
			if err != nil {
				return CacheResponse{}, err
			}

			return CacheResponse{
				Status: status.Status,
			}, nil
		},
	)
}
