package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/migration"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
)

type FabricMigrationRepository struct {
	contract gateway.Contract
}

func NewFabricMigrationRepository(contract gateway.Contract) *FabricMigrationRepository {
	return &FabricMigrationRepository{contract: contract}
}

func (r *FabricMigrationRepository) Get(ctx context.Context, id string) (*migration.Migration, error) {
	result, err := r.contract.EvaluateTransaction(ctx, "GetMigration", id)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate GetMigration for %s: %w", id, err)
	}

	var item migration.Migration
	if err := json.Unmarshal(result, &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal migration %s: %w", id, err)
	}

	return &item, nil
}

func (r *FabricMigrationRepository) Register(ctx context.Context, item *migration.Migration) (*migration.Migration, error) {
	if item == nil {
		return nil, fmt.Errorf("migration is nil")
	}

	if err := item.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	payload, err := json.Marshal(item)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal migration: %w", err)
	}

	_, err = r.contract.SubmitTransaction(ctx, "RegisterMigration", string(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to submit RegisterMigration: %w", err)
	}

	return r.Get(ctx, item.ID)
}

func (r *FabricMigrationRepository) Apply(ctx context.Context, id string) (*migration.Migration, error) {
	result, err := r.submitStateUpdate(ctx, id, "ApplyMigration")
	if err != nil {
		return nil, fmt.Errorf("failed to submit ApplyMigration for %s: %w", id, err)
	}

	var item migration.Migration
	if err := json.Unmarshal(result, &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal applied migration %s: %w", id, err)
	}

	return &item, nil
}

func (r *FabricMigrationRepository) Fail(ctx context.Context, id string) (*migration.Migration, error) {
	result, err := r.submitStateUpdate(ctx, id, "FailMigration")
	if err != nil {
		return nil, fmt.Errorf("failed to submit FailMigration for %s: %w", id, err)
	}

	var item migration.Migration
	if err := json.Unmarshal(result, &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal failed migration %s: %w", id, err)
	}

	return &item, nil
}

func (r *FabricMigrationRepository) submitStateUpdate(ctx context.Context, id, txName string) ([]byte, error) {
	orgs, err := r.GetEndorsementPolicy(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve endorsement policy for %s: %w", id, err)
	}

	if len(orgs) > 0 {
		return r.contract.SubmitTransactionWithOrgs(ctx, orgs, txName, id)
	}

	return r.contract.SubmitTransaction(ctx, txName, id)
}

func (r *FabricMigrationRepository) ListByStatus(ctx context.Context, status string) ([]*migration.Migration, error) {
	result, err := r.contract.EvaluateTransaction(ctx, "ListMigrationsByStatus", status)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate ListMigrationsByStatus for %s: %w", status, err)
	}

	var items []*migration.Migration
	if err := json.Unmarshal(result, &items); err != nil {
		return nil, fmt.Errorf("failed to unmarshal migrations for status %s: %w", status, err)
	}

	return items, nil
}

func (r *FabricMigrationRepository) GetEndorsementPolicy(ctx context.Context, id string) ([]string, error) {
	result, err := r.contract.EvaluateTransaction(ctx, "GetMigrationEndorsementPolicy", id)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate GetMigrationEndorsementPolicy for %s: %w", id, err)
	}

	var orgs []string
	if err := json.Unmarshal(result, &orgs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal endorsement policy for %s: %w", id, err)
	}

	return orgs, nil
}
