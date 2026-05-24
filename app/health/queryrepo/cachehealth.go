package queryrepo

import "context"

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
	return c.cache.GetHealth(ctx)
}
