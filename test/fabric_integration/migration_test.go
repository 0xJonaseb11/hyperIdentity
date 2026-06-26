//go:build fabric_integration

package fabric_integration_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/migration"
)

func TestMigrationCrossBorderEndorsementPolicy(t *testing.T) {
	repo := newMigrationRepository(t)
	ctx := context.Background()

	id := fmt.Sprintf("migration-int-%d", time.Now().UnixNano())
	item := &migration.Migration{
		ID:            id,
		IdentityDID:   "did:hyperidentity:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		SourceCountry: "US",
		TargetCountry: "GB",
		Version:       "1.0.0",
		Description:   "integration cross-border migration",
		Status:        "PENDING",
	}

	registered, err := repo.Register(ctx, item)
	require.NoError(t, err)
	assert.Equal(t, "PENDING", registered.Status)

	orgs, err := repo.GetEndorsementPolicy(ctx, id)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Org1MSP", "Org2MSP"}, orgs)
}

func TestMigrationListByStatus(t *testing.T) {
	repo := newMigrationRepository(t)
	ctx := context.Background()

	id := fmt.Sprintf("migration-list-%d", time.Now().UnixNano())
	item := &migration.Migration{
		ID:            id,
		IdentityDID:   "did:hyperidentity:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		SourceCountry: "US",
		TargetCountry: "DE",
		Version:       "1.0.0",
		Status:        "PENDING",
	}

	_, err := repo.Register(ctx, item)
	require.NoError(t, err)

	list, err := repo.ListByStatus(ctx, "PENDING")
	require.NoError(t, err)

	found := false
	for _, m := range list {
		if m.ID == id {
			found = true
			break
		}
	}
	assert.True(t, found, "registered migration should appear in PENDING list")
}

func TestOrg2GatewayContract(t *testing.T) {
	contract := newOrg2GatewayContract(t)
	_, err := contract.EvaluateTransaction(context.Background(), "GetMigration", "does-not-exist")
	if err == nil {
		t.Fatal("expected error for missing migration")
	}
}

func TestDomesticMigrationApplyOrg1(t *testing.T) {
	repo := newMigrationRepository(t)
	ctx := context.Background()

	id := fmt.Sprintf("migration-domestic-%d", time.Now().UnixNano())
	item := &migration.Migration{
		ID:            id,
		IdentityDID:   "did:hyperidentity:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		SourceCountry: "US",
		TargetCountry: "US",
		Version:       "1.0.0",
		Status:        "PENDING",
	}

	_, err := repo.Register(ctx, item)
	require.NoError(t, err)

	orgs, err := repo.GetEndorsementPolicy(ctx, id)
	require.NoError(t, err)
	assert.Empty(t, orgs)

	applied, err := repo.Apply(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "APPLIED", applied.Status)
}

func TestCrossBorderApplyRejectsOrg1Only(t *testing.T) {
	repo := newOrg1OnlyMigrationRepository(t)
	ctx := context.Background()

	id := fmt.Sprintf("migration-xborder-apply-%d", time.Now().UnixNano())
	item := &migration.Migration{
		ID:            id,
		IdentityDID:   "did:hyperidentity:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		SourceCountry: "US",
		TargetCountry: "GB",
		Version:       "1.0.0",
		Status:        "PENDING",
	}

	_, err := repo.Register(ctx, item)
	require.NoError(t, err)

	orgs, err := repo.GetEndorsementPolicy(ctx, id)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Org1MSP", "Org2MSP"}, orgs)

	_, err = repo.Apply(ctx, id)
	require.Error(t, err)
}

func TestCrossBorderApplySucceedsWithDualOrg(t *testing.T) {
	repo := newMigrationRepository(t)
	ctx := context.Background()

	id := fmt.Sprintf("migration-xborder-success-%d", time.Now().UnixNano())
	item := &migration.Migration{
		ID:            id,
		IdentityDID:   "did:hyperidentity:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		SourceCountry: "US",
		TargetCountry: "GB",
		Version:       "1.0.0",
		Status:        "PENDING",
	}

	_, err := repo.Register(ctx, item)
	require.NoError(t, err)

	applied, err := repo.Apply(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "APPLIED", applied.Status)
}

func TestOrg2GatewayReadsCrossBorderMigration(t *testing.T) {
	org1Repo := newMigrationRepository(t)
	org2Repo := newOrg2MigrationRepository(t)
	ctx := context.Background()

	id := fmt.Sprintf("migration-org2-read-%d", time.Now().UnixNano())
	item := &migration.Migration{
		ID:            id,
		IdentityDID:   "did:hyperidentity:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
		SourceCountry: "US",
		TargetCountry: "FR",
		Version:       "1.0.0",
		Status:        "PENDING",
	}

	_, err := org1Repo.Register(ctx, item)
	require.NoError(t, err)

	got, err := org2Repo.Get(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)

	orgs, err := org2Repo.GetEndorsementPolicy(ctx, id)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"Org1MSP", "Org2MSP"}, orgs)
}
