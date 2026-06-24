package migration_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/migration"
	chaincodetest "github.com/0xJonaseb11/hyperIdentity/internal/chaincode/testing"
)

func TestContract_RegisterAndApplyMigration(t *testing.T) {
	stub := chaincodetest.NewMockStub("migration")
	ctx := stub.NewContext()
	contract := migration.NewContract()

	record := migration.Migration{
		ID:            "migration-001",
		IdentityDID:   "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		SourceCountry: "US",
		TargetCountry: "GB",
		Version:       "1.0.0",
		Description:   "cross-border identity portability",
		Status:        "PENDING",
	}
	payload, err := json.Marshal(record)
	require.NoError(t, err)

	err = contract.RegisterMigration(ctx, string(payload))
	require.NoError(t, err)

	got, err := contract.GetMigration(ctx, record.ID)
	require.NoError(t, err)
	assert.Equal(t, "PENDING", got.Status)

	applied, err := contract.ApplyMigration(ctx, record.ID)
	require.NoError(t, err)
	assert.Equal(t, "APPLIED", applied.Status)
}

func TestContract_FailMigration(t *testing.T) {
	stub := chaincodetest.NewMockStub("migration")
	ctx := stub.NewContext()
	contract := migration.NewContract()

	record := migration.Migration{
		ID:            "migration-fail",
		IdentityDID:   "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		SourceCountry: "US",
		TargetCountry: "DE",
		Version:       "1.0.0",
		Status:        "PENDING",
	}
	payload, err := json.Marshal(record)
	require.NoError(t, err)
	require.NoError(t, contract.RegisterMigration(ctx, string(payload)))

	failed, err := contract.FailMigration(ctx, record.ID)
	require.NoError(t, err)
	assert.Equal(t, "FAILED", failed.Status)
}

func TestContract_ListMigrationsByStatus(t *testing.T) {
	stub := chaincodetest.NewMockStub("migration")
	ctx := stub.NewContext()
	contract := migration.NewContract()

	for _, id := range []string{"migration-001", "migration-002"} {
		record := migration.Migration{
			ID:            id,
			IdentityDID:   "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			SourceCountry: "US",
			TargetCountry: "GB",
			Version:       "1.0.0",
			Status:        "PENDING",
		}
		payload, err := json.Marshal(record)
		require.NoError(t, err)
		require.NoError(t, contract.RegisterMigration(ctx, string(payload)))
	}

	list, err := contract.ListMigrationsByStatus(ctx, "PENDING")
	require.NoError(t, err)
	assert.Len(t, list, 2)
}
