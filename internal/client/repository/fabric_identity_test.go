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

func TestFabricIdentityRepository_IssueUsesSubmitOrgs(t *testing.T) {
	var submittedOrgs []string
	contract := &gateway.MockContract{
		SubmitWithOrgsFn: func(_ context.Context, orgs []string, name string, _ ...string) ([]byte, error) {
			submittedOrgs = orgs
			assert.Equal(t, "IssueIdentity", name)
			return nil, nil
		},
		EvaluateFn: func(_ context.Context, name string, _ ...string) ([]byte, error) {
			if name == "GetIdentity" {
				payload, err := json.Marshal(identity.Identity{ID: testDID, Nationality: "US", Status: "ACTIVE"})
				require.NoError(t, err)
				return payload, nil
			}
			return nil, nil
		},
	}

	repo := repository.NewFabricIdentityRepository(contract, "Org1MSP", "Org2MSP")
	input := &identity.IssueInput{
		ID: testDID,
		LegalName: identity.LegalName{
			GivenNames: []string{"Jane"},
			FamilyName: "Doe",
		},
		BirthDate:   631152000,
		Nationality: "US",
		Status:      "ACTIVE",
	}

	_, err := repo.Issue(context.Background(), input)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Org1MSP", "Org2MSP"}, submittedOrgs)
}
