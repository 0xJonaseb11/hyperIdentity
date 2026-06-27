package identity_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	chaincodetest "github.com/0xJonaseb11/hyperIdentity/internal/chaincode/testing"
)

const testDID = "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func TestIdentityContract_IssueIdentity(t *testing.T) {
	stub := chaincodetest.NewMockStub("identity")
	ctx := stub.NewContext()
	contract := identity.NewContract()

	payload, err := json.Marshal(map[string]any{
		"id": testDID,
		"legalName": map[string]any{
			"givenNames": []string{"Jane"},
			"familyName": "Doe",
		},
		"birthDate":   int64(631152000),
		"nationality": "US",
		"status":      "ACTIVE",
	})
	require.NoError(t, err)

	err = contract.IssueIdentity(ctx, string(payload))
	require.NoError(t, err)

	stored, err := contract.GetIdentity(ctx, testDID)
	require.NoError(t, err)
	assert.Equal(t, testDID, stored.ID)
	assert.Equal(t, "US", stored.Nationality)
	assert.Equal(t, "ACTIVE", stored.Status)

	pii, err := contract.GetIdentityPII(ctx, testDID)
	require.NoError(t, err)
	assert.Equal(t, "Doe", pii.LegalName.FamilyName)

	issued, ok := stub.Event("IdentityIssued")
	require.True(t, ok)
	assert.Equal(t, testDID, string(issued))
}

func TestIdentityContract_SuspendIdentity(t *testing.T) {
	stub := chaincodetest.NewMockStub("identity")
	ctx := stub.NewContext()
	contract := identity.NewContract()

	payload, err := json.Marshal(map[string]any{
		"id": testDID,
		"legalName": map[string]any{
			"givenNames": []string{"Jane"},
			"familyName": "Doe",
		},
		"birthDate":   int64(631152000),
		"nationality": "US",
		"status":      "ACTIVE",
	})
	require.NoError(t, err)
	require.NoError(t, contract.IssueIdentity(ctx, string(payload)))
	require.NoError(t, contract.SuspendIdentity(ctx, testDID))

	stored, err := contract.GetIdentity(ctx, testDID)
	require.NoError(t, err)
	assert.Equal(t, "SUSPENDED", stored.Status)
}

func TestIdentityContract_EraseIdentity(t *testing.T) {
	stub := chaincodetest.NewMockStub("identity")
	ctx := stub.NewContext()
	contract := identity.NewContract()

	payload, err := json.Marshal(map[string]any{
		"id": testDID,
		"legalName": map[string]any{
			"givenNames": []string{"Jane"},
			"familyName": "Doe",
		},
		"birthDate":   int64(631152000),
		"nationality": "US",
		"status":      "ACTIVE",
	})
	require.NoError(t, err)
	require.NoError(t, contract.IssueIdentity(ctx, string(payload)))
	require.NoError(t, contract.EraseIdentity(ctx, testDID))

	stored, err := contract.GetIdentity(ctx, testDID)
	require.NoError(t, err)
	assert.Equal(t, "INACTIVE", stored.Status)
	assert.Empty(t, stored.Nationality)

	_, err = contract.GetIdentityPII(ctx, testDID)
	assert.Error(t, err)

	erased, ok := stub.Event("IdentityErased")
	require.True(t, ok)
	assert.Equal(t, testDID, string(erased))
}

func TestIdentityContract_CrossBorderEndorsement(t *testing.T) {
	stub := chaincodetest.NewMockStub("identity")
	ctx := stub.NewContext()
	contract := identity.NewContract()

	payload, err := json.Marshal(map[string]any{
		"id": testDID,
		"legalName": map[string]any{
			"givenNames": []string{"Jane"},
			"familyName": "Doe",
		},
		"birthDate":      int64(631152000),
		"nationality":    "US",
		"issuingCountry": "GB",
		"status":         "ACTIVE",
	})
	require.NoError(t, err)
	require.NoError(t, contract.IssueIdentity(ctx, string(payload)))

	orgs, err := contract.GetIdentityEndorsementPolicy(ctx, testDID)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Org1MSP", "Org2MSP"}, orgs)
}

func TestIdentity_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   identity.Identity
		wantErr bool
	}{
		{
			name: "valid identity",
			input: identity.Identity{
				ID:          testDID,
				Nationality: "US",
				Status:      "ACTIVE",
			},
			wantErr: false,
		},
		{
			name: "invalid did",
			input: identity.Identity{
				ID:          "did:invalid",
				Nationality: "US",
				Status:      "ACTIVE",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}
