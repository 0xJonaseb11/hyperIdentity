package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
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
	return r.store.Get(ctx, id)
}

func (r *CachedIdentityRepository) Save(ctx context.Context, item *identity.Identity) error {
	if item == nil {
		return fmt.Errorf("identity is nil")
	}
	return r.store.Save(ctx, item)
}
