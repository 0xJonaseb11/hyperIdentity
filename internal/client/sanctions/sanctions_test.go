package sanctions_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/client/sanctions"
)

type memCache struct {
	data map[string][]byte
}

func (m *memCache) Get(_ context.Context, key string) ([]byte, error) {
	if m.data == nil {
		return nil, nil
	}
	return m.data[key], nil
}

func (m *memCache) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	if m.data == nil {
		m.data = make(map[string][]byte)
	}
	m.data[key] = value
	return nil
}

func TestHTTPOracle_Check(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/check", r.URL.Path)
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))

		var req sanctions.CheckRequest
		require.NoError(t, json.NewDecoder(r.Body).Decode(&req))
		assert.Equal(t, "Doe", req.FamilyName)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"listed": false})
	}))
	defer server.Close()

	oracle := sanctions.NewHTTPOracle(server.URL, "test-key", server.Client())
	result, err := oracle.Check(context.Background(), sanctions.CheckRequest{
		GivenNames:  []string{"Jane"},
		FamilyName:  "Doe",
		CountryCode: "US",
	})
	require.NoError(t, err)
	assert.False(t, result.Listed)
}

func TestCachedChecker_UsesCache(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_ = json.NewEncoder(w).Encode(map[string]bool{"listed": true, "matched": true})
	}))
	defer server.Close()

	oracle := sanctions.NewHTTPOracle(server.URL, "", server.Client())
	cache := &memCache{}
	checker := sanctions.NewCachedChecker(oracle, cache, time.Hour)

	req := sanctions.CheckRequest{
		GivenNames:  []string{"Jane"},
		FamilyName:  "Doe",
		CountryCode: "US",
	}

	first, err := checker.Check(context.Background(), req)
	require.NoError(t, err)
	assert.True(t, first.Listed)
	assert.False(t, first.Cached)

	second, err := checker.Check(context.Background(), req)
	require.NoError(t, err)
	assert.True(t, second.Listed)
	assert.True(t, second.Cached)
	assert.Equal(t, 1, calls)
}
