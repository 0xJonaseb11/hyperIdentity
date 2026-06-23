package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/pkg/redis"
)

type IdentityStore interface {
	Get(ctx context.Context, id string) (*identity.Identity, error)
	Save(ctx context.Context, item *identity.Identity) error
}

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

type CachedIdentityRepository struct {
	store IdentityStore
	cache Cache
	ttl   time.Duration
}

func NewCachedIdentityRepository(store IdentityStore, cache Cache, ttl time.Duration) *CachedIdentityRepository {
	return &CachedIdentityRepository{
		store: store,
		cache: cache,
		ttl:   ttl,
	}
}

func (r *CachedIdentityRepository) Get(ctx context.Context, id string) (*identity.Identity, error) {
	cacheKey := identityCacheKey(id)

	if cached, err := r.cache.Get(ctx, cacheKey); err == nil && len(cached) > 0 {
		var item identity.Identity
		if err := json.Unmarshal(cached, &item); err == nil {
			return &item, nil
		}
	}

	item, err := r.store.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(item)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal identity for cache: %w", err)
	}

	if err := r.cache.Set(ctx, cacheKey, data, r.ttl); err != nil {
		return nil, fmt.Errorf("failed to cache identity %s: %w", id, err)
	}

	return item, nil
}

func (r *CachedIdentityRepository) Save(ctx context.Context, item *identity.Identity) error {
	if item == nil {
		return fmt.Errorf("identity is nil")
	}

	if err := r.store.Save(ctx, item); err != nil {
		return err
	}

	data, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("failed to marshal identity for cache: %w", err)
	}

	if err := r.cache.Set(ctx, identityCacheKey(item.ID), data, r.ttl); err != nil {
		return fmt.Errorf("failed to update identity cache: %w", err)
	}

	return nil
}

func identityCacheKey(id string) string {
	return "identity:" + id
}

func NewRedisCache(client *redis.Client) *RedisCache {
	return NewRedisCacheFuncs(client.Get, client.Set)
}
