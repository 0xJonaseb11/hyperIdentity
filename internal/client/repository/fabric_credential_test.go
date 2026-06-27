package repository_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/repository"
)

func TestFabricCredentialRepository_Get(t *testing.T) {
	expected := credential.Credential{ID: "cred-1", Status: "ACTIVE", Type: "passport"}
	payload, err := json.Marshal(expected)
	require.NoError(t, err)

	contract := &gateway.MockContract{
		EvaluateFn: func(_ context.Context, name string, args ...string) ([]byte, error) {
			assert.Equal(t, "GetCredential", name)
			assert.Equal(t, "cred-1", args[0])
			return payload, nil
		},
	}

	repo := repository.NewFabricCredentialRepository(contract)
	got, err := repo.Get(context.Background(), "cred-1")
	require.NoError(t, err)
	assert.Equal(t, expected.ID, got.ID)
	assert.Equal(t, expected.Type, got.Type)
}

func TestFabricCredentialRepository_Issue(t *testing.T) {
	expected := credential.Credential{
		ID:        "cred-2",
		HolderDID: "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		IssuerDID: "did:hyperidentity:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		Type:      "visa",
		Status:    "ACTIVE",
		IssuedAt:  1,
	}
	payload, err := json.Marshal(expected)
	require.NoError(t, err)

	contract := &gateway.MockContract{
		SubmitFn: func(_ context.Context, name string, _ ...string) ([]byte, error) {
			assert.Equal(t, "IssueCredential", name)
			return nil, nil
		},
		EvaluateFn: func(_ context.Context, name string, args ...string) ([]byte, error) {
			assert.Equal(t, "GetCredential", name)
			assert.Equal(t, "cred-2", args[0])
			return payload, nil
		},
	}

	repo := repository.NewFabricCredentialRepository(contract)
	issued, err := repo.Issue(context.Background(), &expected)
	require.NoError(t, err)
	assert.Equal(t, "cred-2", issued.ID)
}
