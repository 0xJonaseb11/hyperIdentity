package repository_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/repository"
)

const testDID = "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func TestFabricIdentityRepository_Get(t *testing.T) {
	expected := identity.Identity{ID: testDID, Nationality: "US", Status: "ACTIVE"}
	payload, err := json.Marshal(expected)
	require.NoError(t, err)

	contract := &gateway.MockContract{
		EvaluateFn: func(_ context.Context, name string, args ...string) ([]byte, error) {
			assert.Equal(t, "GetIdentity", name)
			assert.Equal(t, testDID, args[0])
			return payload, nil
		},
	}

	repo := repository.NewFabricIdentityRepository(contract)
	got, err := repo.Get(context.Background(), testDID)
	require.NoError(t, err)
	assert.Equal(t, expected.ID, got.ID)
	assert.Equal(t, expected.Nationality, got.Nationality)
}
