package query

import (
	"context"
	"simpleforge/locallib/locallog"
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
	logger := locallog.AppLogger(ctx, domain, "get_cache_health")
	logger.Info("get cache health started")

	err := q.cacheHealthRepo.GetHealth(ctx)
	if err != nil {
		return CacheHealthResponse{}, err
	}

	output := CacheHealthResponse{
		Status: "ok",
	}

	logger.Info(
		"get cache health completed",
		"status", output.Status,
		locallog.DurationMsKey, locallog.RequestDurationMs(ctx),
	)
	logger.Debug("output", locallog.StructKey, output)

	return output, nil
}
