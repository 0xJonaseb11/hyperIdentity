package endorsement_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/endorsement"
	chaincodetest "github.com/0xJonaseb11/hyperIdentity/internal/chaincode/testing"
)

func TestApplyCrossBorder(t *testing.T) {
	stub := chaincodetest.NewMockStub("endorsement")
	ctx := stub.NewContext()

	require.NoError(t, endorsement.ApplyCrossBorder(ctx, "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"))

	policy, err := stub.GetStateValidationParameter("did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	require.NoError(t, err)
	assert.NotEmpty(t, policy)

	orgs, err := endorsement.ListOrgs(ctx, "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Org1MSP", "Org2MSP"}, orgs)
}
