package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"simpleforge/domain/client"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Redis[T any] struct {
	cache *redis.Client
	key   string
}

func NewRedis[T any](client *redis.Client, key string) Redis[T] {
	return Redis[T]{
		cache: client,
		key:   key,
	}
}

func (r *Redis[T]) ZAdd(ctx context.Context, members ...redis.Z) *redis.IntCmd {
	return r.ZAdd(ctx, members...)
}

func (r *Redis[T]) GetAllOrdered(ctx context.Context) ([]T, error) {
	clientId := client.ClientId(uuid.New()) //localctx.GetClientId(ctx)
	prefix := fmt.Sprintf("client:%s:key:%s", clientId, r.key)

	ids, err := r.cache.ZRangeArgs(ctx, redis.ZRangeArgs{Key: fmt.Sprintf("%s:score", prefix), Start: 0, Stop: -1}).Result()
	if err != nil {
		return nil, err
	}

	if len(ids) == 0 {
		return nil, nil
	}

	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = prefix + ":" + id
	}

	vals, err := r.cache.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	result := make([]T, 0, len(vals))

	for _, v := range vals {
		if v == nil {
			continue // cache miss
		}

		var attributeGroup T
		if err := json.Unmarshal([]byte(v.(string)), &attributeGroup); err != nil {
			continue
		}

		result = append(result, attributeGroup)
	}

	return result, nil
}
