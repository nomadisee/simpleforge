package repo

import (
	"context"
	"simpleforge/locallib/locallog"
)

type CacheHealthCache interface {
	GetHealth(ctx context.Context) error
}

type CacheHealthRepo struct {
	cache CacheHealthCache
}

func NewCacheHealthRepo(cache CacheHealthCache) CacheHealthRepo {
	return CacheHealthRepo{cache: cache}
}

func (c CacheHealthRepo) GetHealth(ctx context.Context) error {
	logger := locallog.AppLogger(ctx, domain, "get_health")

	err := c.cache.GetHealth(ctx)
	if err != nil {
		logger.Error("failed to get cache health", locallog.ErrorKey, err)
		return err
	}

	return nil
}
