package migration_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/migration"
	chaincodetest "github.com/0xJonaseb11/hyperIdentity/internal/chaincode/testing"
)

func TestContract_CrossBorderEndorsementPolicy(t *testing.T) {
	stub := chaincodetest.NewMockStub("migration")
	ctx := stub.NewContext()
	contract := migration.NewContract()

	record := migration.Migration{
		ID:            "migration-sbe",
		IdentityDID:   "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		SourceCountry: "US",
		TargetCountry: "GB",
		Version:       "1.0.0",
		Status:        "PENDING",
	}
	payload, err := json.Marshal(record)
	require.NoError(t, err)

	require.NoError(t, contract.RegisterMigration(ctx, string(payload)))

	orgs, err := contract.GetMigrationEndorsementPolicy(ctx, record.ID)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Org1MSP", "Org2MSP"}, orgs)
}

func TestContract_DomesticMigrationSkipsStateEndorsement(t *testing.T) {
	stub := chaincodetest.NewMockStub("migration")
	ctx := stub.NewContext()
	contract := migration.NewContract()

	record := migration.Migration{
		ID:            "migration-domestic",
		IdentityDID:   "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		SourceCountry: "US",
		TargetCountry: "US",
		Version:       "1.0.0",
		Status:        "PENDING",
	}
	payload, err := json.Marshal(record)
	require.NoError(t, err)

	require.NoError(t, contract.RegisterMigration(ctx, string(payload)))

	orgs, err := contract.GetMigrationEndorsementPolicy(ctx, record.ID)
	require.NoError(t, err)
	assert.Empty(t, orgs)
}
