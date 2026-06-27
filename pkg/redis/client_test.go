package redis_test

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/pkg/redis"
)

func TestClientPingGetSetClose(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	client, err := redis.NewClient(redis.Config{Addr: mr.Addr(), PoolSize: 10})
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.Close() })

	ctx := context.Background()
	require.NoError(t, client.Ping(ctx))

	require.NoError(t, client.Set(ctx, "k", []byte("v"), time.Minute))
	val, err := client.Get(ctx, "k")
	require.NoError(t, err)
	assert.Equal(t, []byte("v"), val)

	missing, err := client.Get(ctx, "missing")
	require.NoError(t, err)
	assert.Nil(t, missing)
}

func TestNewClientDefaultPoolSize(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	client, err := redis.NewClient(redis.Config{Addr: mr.Addr(), PoolSize: 0})
	require.NoError(t, err)
	_ = client.Close()
}
