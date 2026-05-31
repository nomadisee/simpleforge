package cache

import (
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
