package repository_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/migration"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/repository"
)

func TestFabricMigrationRepository_ApplyUsesEndorsingOrgs(t *testing.T) {
	var submittedOrgs []string
	var submittedTx string

	contract := &gateway.MockContract{
		EvaluateFn: func(_ context.Context, name string, args ...string) ([]byte, error) {
			switch name {
			case "GetMigrationEndorsementPolicy":
				return json.Marshal([]string{"Org1MSP", "Org2MSP"})
			case "ApplyMigration":
				item := migration.Migration{ID: args[0], Status: "APPLIED"}
				return json.Marshal(item)
			default:
				return nil, nil
			}
		},
		SubmitWithOrgsFn: func(_ context.Context, orgs []string, name string, args ...string) ([]byte, error) {
			submittedOrgs = orgs
			submittedTx = name
			item := migration.Migration{ID: args[0], Status: "APPLIED"}
			return json.Marshal(item)
		},
	}

	repo := repository.NewFabricMigrationRepository(contract)
	applied, err := repo.Apply(context.Background(), "migration-001")
	require.NoError(t, err)
	assert.Equal(t, "APPLIED", applied.Status)
	assert.Equal(t, "ApplyMigration", submittedTx)
	assert.ElementsMatch(t, []string{"Org1MSP", "Org2MSP"}, submittedOrgs)
}

func TestFabricMigrationRepository_ApplyDomesticSkipsEndorsingOrgs(t *testing.T) {
	var usedOrgs bool

	contract := &gateway.MockContract{
		EvaluateFn: func(_ context.Context, name string, _ ...string) ([]byte, error) {
			if name == "GetMigrationEndorsementPolicy" {
				return json.Marshal([]string{})
			}
			return nil, nil
		},
		SubmitFn: func(_ context.Context, name string, args ...string) ([]byte, error) {
			assert.Equal(t, "ApplyMigration", name)
			item := migration.Migration{ID: args[0], Status: "APPLIED"}
			return json.Marshal(item)
		},
		SubmitWithOrgsFn: func(_ context.Context, orgs []string, _ string, _ ...string) ([]byte, error) {
			usedOrgs = len(orgs) > 0
			return nil, nil
		},
	}

	repo := repository.NewFabricMigrationRepository(contract)
	applied, err := repo.Apply(context.Background(), "migration-domestic")
	require.NoError(t, err)
	assert.Equal(t, "APPLIED", applied.Status)
	assert.False(t, usedOrgs)
}

func TestFabricMigrationRepository_ListByStatus(t *testing.T) {
	items := []*migration.Migration{{ID: "m-1", Status: "PENDING"}}
	payload, err := json.Marshal(items)
	require.NoError(t, err)

	contract := &gateway.MockContract{
		EvaluateFn: func(_ context.Context, name string, args ...string) ([]byte, error) {
			assert.Equal(t, "ListMigrationsByStatus", name)
			assert.Equal(t, "PENDING", args[0])
			return payload, nil
		},
	}

	repo := repository.NewFabricMigrationRepository(contract)
	list, err := repo.ListByStatus(context.Background(), "PENDING")
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, "m-1", list[0].ID)
}
