package repository_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/repository"
)

type memoryCache struct {
	data map[string][]byte
}

func (m *memoryCache) Get(_ context.Context, key string) ([]byte, error) {
	return m.data[key], nil
}

func (m *memoryCache) Set(_ context.Context, key string, value []byte, _ time.Duration) error {
	m.data[key] = value
	return nil
}

type stubIdentityStore struct {
	item *identity.Identity
}

func (s *stubIdentityStore) Get(_ context.Context, _ string) (*identity.Identity, error) {
	return s.item, nil
}

func (s *stubIdentityStore) GetPII(_ context.Context, id string) (*identity.IdentityPII, error) {
	return &identity.IdentityPII{
		ID:        id,
		LegalName: identity.LegalName{GivenNames: []string{"Jane"}, FamilyName: "Doe"},
		BirthDate: 631152000,
	}, nil
}

func (s *stubIdentityStore) Issue(_ context.Context, input *identity.IssueInput) (*identity.Identity, error) {
	return &identity.Identity{ID: input.ID, Nationality: input.Nationality, Status: "ACTIVE"}, nil
}

func (s *stubIdentityStore) Erase(_ context.Context, id string) (*identity.Identity, error) {
	return &identity.Identity{ID: id, Status: "INACTIVE"}, nil
}

func TestCachedIdentityRepository_GetUsesCache(t *testing.T) {
	item := &identity.Identity{ID: testDID, Nationality: "US", Status: "ACTIVE"}
	payload, err := json.Marshal(item)
	require.NoError(t, err)

	cache := &memoryCache{data: map[string][]byte{"identity:" + testDID: payload}}
	store := &stubIdentityStore{item: &identity.Identity{ID: "should-not-be-used"}}

	repo := repository.NewCachedIdentityRepository(store, cache, 5*time.Minute)
	got, err := repo.Get(context.Background(), testDID)
	require.NoError(t, err)
	assert.Equal(t, "US", got.Nationality)
}

func TestCachedIdentityRepository_GetFallsBackToStore(t *testing.T) {
	item := &identity.Identity{ID: testDID, Nationality: "KE", Status: "ACTIVE"}
	cache := &memoryCache{data: map[string][]byte{}}
	store := &stubIdentityStore{item: item}

	repo := repository.NewCachedIdentityRepository(store, cache, 5*time.Minute)
	got, err := repo.Get(context.Background(), testDID)
	require.NoError(t, err)
	assert.Equal(t, "KE", got.Nationality)

	cached, ok := cache.data["identity:"+testDID]
	require.True(t, ok)
	assert.NotEmpty(t, cached)
}

func TestCachedIdentityRepository_IssueUpdatesCache(t *testing.T) {
	cache := &memoryCache{data: map[string][]byte{}}
	store := &stubIdentityStore{}
	repo := repository.NewCachedIdentityRepository(store, cache, 5*time.Minute)

	input := &identity.IssueInput{
		ID:          testDID,
		Nationality: "US",
		Status:      "ACTIVE",
	}
	issued, err := repo.Issue(context.Background(), input)
	require.NoError(t, err)
	assert.Equal(t, testDID, issued.ID)

	cached, ok := cache.data["identity:"+testDID]
	require.True(t, ok)
	assert.NotEmpty(t, cached)
}

func TestCachedIdentityRepository_EraseUpdatesCache(t *testing.T) {
	item := &identity.Identity{ID: testDID, Nationality: "US", Status: "ACTIVE"}
	payload, err := json.Marshal(item)
	require.NoError(t, err)

	cache := &memoryCache{data: map[string][]byte{"identity:" + testDID: payload}}
	store := &stubIdentityStore{item: item}
	repo := repository.NewCachedIdentityRepository(store, cache, 5*time.Minute)

	erased, err := repo.Erase(context.Background(), testDID)
	require.NoError(t, err)
	assert.Equal(t, "INACTIVE", erased.Status)

	var cached identity.Identity
	require.NoError(t, json.Unmarshal(cache.data["identity:"+testDID], &cached))
	assert.Equal(t, "INACTIVE", cached.Status)
}
