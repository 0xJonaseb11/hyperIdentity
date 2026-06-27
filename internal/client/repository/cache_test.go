package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/client/repository"
)

func TestRedisCacheGetSet(t *testing.T) {
	store := map[string][]byte{}
	cache := repository.NewRedisCacheFuncs(
		func(_ context.Context, key string) ([]byte, error) {
			return store[key], nil
		},
		func(_ context.Context, key string, value []byte, _ time.Duration) error {
			store[key] = value
			return nil
		},
	)

	ctx := context.Background()
	require.NoError(t, cache.Set(ctx, "identity:1", []byte("data"), time.Minute))
	val, err := cache.Get(ctx, "identity:1")
	require.NoError(t, err)
	assert.Equal(t, []byte("data"), val)
}

func TestRedisCacheUnconfigured(t *testing.T) {
	cache := repository.NewRedisCacheFuncs(nil, nil)
	ctx := context.Background()
	_, err := cache.Get(ctx, "k")
	assert.Error(t, err)
	assert.Error(t, cache.Set(ctx, "k", []byte("v"), time.Minute))
}
