package cache

import (
	"context"

	"github.com/redis/go-redis/v9"
)

const healthCacheKey = "health"

type HealthCache struct {
	Redis[any]
}

func NewHealthCache(client *redis.Client) *HealthCache {
	return &HealthCache{
		Redis: NewRedis[any](client, healthCacheKey),
	}
}

func (c *HealthCache) GetHealth(ctx context.Context) error {
	return c.Redis.cache.Ping(ctx).Err()
}
