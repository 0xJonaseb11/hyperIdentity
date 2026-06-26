package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
)

type IdentityStore interface {
	Get(ctx context.Context, id string) (*identity.Identity, error)
	GetPII(ctx context.Context, id string) (*identity.IdentityPII, error)
	Issue(ctx context.Context, input *identity.IssueInput) (*identity.Identity, error)
	Erase(ctx context.Context, id string) (*identity.Identity, error)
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

	if err := r.setCache(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (r *CachedIdentityRepository) GetPII(ctx context.Context, id string) (*identity.IdentityPII, error) {
	return r.store.GetPII(ctx, id)
}

func (r *CachedIdentityRepository) Issue(ctx context.Context, input *identity.IssueInput) (*identity.Identity, error) {
	item, err := r.store.Issue(ctx, input)
	if err != nil {
		return nil, err
	}

	if err := r.setCache(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (r *CachedIdentityRepository) Erase(ctx context.Context, id string) (*identity.Identity, error) {
	item, err := r.store.Erase(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := r.setCache(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (r *CachedIdentityRepository) setCache(ctx context.Context, item *identity.Identity) error {
	data, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("failed to marshal identity for cache: %w", err)
	}

	if err := r.cache.Set(ctx, identityCacheKey(item.ID), data, r.ttl); err != nil {
		return fmt.Errorf("failed to cache identity %s: %w", item.ID, err)
	}

	return nil
}

func identityCacheKey(id string) string {
	return "identity:" + id
}

func NewRedisCache(client RedisClient) *RedisCache {
	return NewRedisCacheFuncs(client.Get, client.Set)
}

type RedisClient interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}
