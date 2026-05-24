package query

import (
	"context"
)

type CacheHealthRepo interface {
	GetHealth(ctx context.Context) error
}

type CacheHealthQuery struct {
	cacheHealthRepo CacheHealthRepo
}

type CacheHealthResponse struct {
	Status string
}

func NewCacheHealthQuery(cacheHealthRepo CacheHealthRepo) CacheHealthQuery {
	return CacheHealthQuery{
		cacheHealthRepo: cacheHealthRepo,
	}
}

func (q CacheHealthQuery) Execute(ctx context.Context) (CacheHealthResponse, error) {
	err := q.cacheHealthRepo.GetHealth(ctx)
	if err != nil {
		return CacheHealthResponse{}, err
	}

	return CacheHealthResponse{
		Status: "ok",
	}, nil
}
