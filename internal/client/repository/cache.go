package repository

import (
	"context"
	"fmt"
	"time"
)

type RedisCache struct {
	get func(ctx context.Context, key string) ([]byte, error)
	set func(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

func NewRedisCacheFuncs(
	getFn func(ctx context.Context, key string) ([]byte, error),
	setFn func(ctx context.Context, key string, value []byte, ttl time.Duration) error,
) *RedisCache {
	return &RedisCache{get: getFn, set: setFn}
}

func (c *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
	if c.get == nil {
		return nil, fmt.Errorf("cache get not configured")
	}
	return c.get(ctx, key)
}

func (c *RedisCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if c.set == nil {
		return fmt.Errorf("cache set not configured")
	}
	return c.set(ctx, key, value, ttl)
}
