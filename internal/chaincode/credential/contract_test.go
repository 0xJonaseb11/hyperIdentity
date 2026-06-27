package credential_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
	chaincodetest "github.com/0xJonaseb11/hyperIdentity/internal/chaincode/testing"
)

func TestCredentialContract_IssueCredentialBatch(t *testing.T) {
	stub := chaincodetest.NewMockStub("credential")
	ctx := stub.NewContext()
	contract := credential.NewContract()

	creds := []credential.Credential{
		{
			ID:        "cred-1",
			HolderDID: "did:hyperidentity:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
			IssuerDID: "did:hyperidentity:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
			Type:      "passport",
			Status:    "ACTIVE",
			IssuedAt:  1,
		},
		{
			ID:        "cred-2",
			HolderDID: "did:hyperidentity:dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd",
			IssuerDID: "did:hyperidentity:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
			Type:      "visa",
			Status:    "ACTIVE",
			IssuedAt:  1,
		},
	}

	payload, err := json.Marshal(creds)
	require.NoError(t, err)

	batch, err := contract.IssueCredentialBatch(ctx, string(payload))
	require.NoError(t, err)
	assert.Equal(t, 2, batch.Count)
	assert.NotEmpty(t, batch.RootHash)

	_, err = contract.GetCredential(ctx, "cred-1")
	require.NoError(t, err)
	assert.Len(t, batch.DocumentHashes, 2)

	proof, err := contract.GetBatchDisclosureProof(ctx, batch.ID, 0)
	require.NoError(t, err)
	assert.Equal(t, batch.RootHash, proof.RootHash)
	assert.Equal(t, batch.DocumentHashes[0], proof.Leaf)
	assert.NotEmpty(t, proof.Path)
}

func TestCredentialContract_CrossBorderEndorsement(t *testing.T) {
	stub := chaincodetest.NewMockStub("credential")
	ctx := stub.NewContext()
	contract := credential.NewContract()

	cred := credential.Credential{
		ID:            "cred-xborder",
		HolderDID:     "did:hyperidentity:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		IssuerDID:     "did:hyperidentity:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		Type:          "visa",
		Status:        "ACTIVE",
		IssuedAt:      1,
		HolderCountry: "US",
		IssuerCountry: "GB",
	}
	payload, err := json.Marshal(cred)
	require.NoError(t, err)
	require.NoError(t, contract.IssueCredential(ctx, string(payload)))

	orgs, err := contract.GetCredentialEndorsementPolicy(ctx, cred.ID)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Org1MSP", "Org2MSP"}, orgs)
}

func TestMerkleRoot(t *testing.T) {
	root, err := credential.MerkleRoot([]string{"a", "b", "c"})
	require.NoError(t, err)
	assert.NotEmpty(t, root)

	_, err = credential.MerkleRoot(nil)
	assert.Error(t, err)
}
