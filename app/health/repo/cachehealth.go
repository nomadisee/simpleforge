package repo

import (
	"context"
	"simpleforge/locallib/llog"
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
	logger := llog.AppLogger(ctx, domain, "get_health")

	err := c.cache.GetHealth(ctx)
	if err != nil {
		logger.Error("failed to get cache health", llog.ErrorKey, err)
		return err
	}

	return nil
}
