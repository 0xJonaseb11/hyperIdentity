package redis_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/pkg/redis"
)

func TestParseRedisURL(t *testing.T) {
	cfg, err := redis.ParseRedisURL("redis://:secret@localhost:6379/2")
	require.NoError(t, err)
	assert.Equal(t, "localhost:6379", cfg.Addr)
	assert.Equal(t, "secret", cfg.Password)
	assert.Equal(t, 2, cfg.DB)
	assert.Equal(t, 10, cfg.PoolSize)

	cfg, err = redis.ParseRedisURL("localhost:6380")
	require.NoError(t, err)
	assert.Equal(t, "localhost:6380", cfg.Addr)
}
