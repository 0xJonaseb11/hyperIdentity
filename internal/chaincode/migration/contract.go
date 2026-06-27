package migration

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/keys"
)

type Contract struct {
	contractapi.Contract
}

func NewContract() *Contract {
	c := &Contract{}
	c.Name = "migration"
	return c
}

func (c *Contract) RegisterMigration(ctx contractapi.TransactionContextInterface, migrationJSON string) error {
	var record Migration
	if err := json.Unmarshal([]byte(migrationJSON), &record); err != nil {
		return fmt.Errorf("invalid migration JSON: %w", err)
	}

	if record.Status == "" {
		record.Status = "PENDING"
	}
	if record.CreatedAt == 0 {
		record.CreatedAt = time.Now().Unix()
	}

	if err := record.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	if existing, _ := ctx.GetStub().GetState(migrationKey(record.ID)); len(existing) > 0 {
		return fmt.Errorf("migration %s already exists", record.ID)
	}

	key := migrationKey(record.ID)
	if err := c.store(ctx, &record); err != nil {
		return err
	}

	if requiresCrossBorderEndorsement(&record) {
		if err := applyCrossBorderEndorsement(ctx, key); err != nil {
			return err
		}
	}

	return nil
}

func (c *Contract) GetMigration(ctx contractapi.TransactionContextInterface, id string) (*Migration, error) {
	if id == "" {
		return nil, fmt.Errorf("migration id is required")
	}

	data, err := ctx.GetStub().GetState(migrationKey(id))
	if err != nil {
		return nil, fmt.Errorf("failed to read migration %s: %w", id, err)
	}
	if data == nil {
		return nil, fmt.Errorf("migration %s not found", id)
	}

	var record Migration
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, fmt.Errorf("failed to unmarshal migration %s: %w", id, err)
	}

	return &record, nil
}

func (c *Contract) ApplyMigration(ctx contractapi.TransactionContextInterface, id string) (*Migration, error) {
	record, err := c.GetMigration(ctx, id)
	if err != nil {
		return nil, err
	}

	if record.Status == "APPLIED" {
		return record, nil
	}
	if record.Status == "FAILED" {
		return nil, fmt.Errorf("migration %s is failed", id)
	}

	if err := c.removeStatusIndex(ctx, record); err != nil {
		return nil, err
	}

	record.Status = "APPLIED"
	record.AppliedAt = time.Now().Unix()

	if err := c.store(ctx, record); err != nil {
		return nil, err
	}

	if err := ctx.GetStub().SetEvent("MigrationApplied", []byte(record.ID)); err != nil {
		return nil, fmt.Errorf("failed to emit event: %w", err)
	}

	return record, nil
}

func (c *Contract) FailMigration(ctx contractapi.TransactionContextInterface, id string) (*Migration, error) {
	record, err := c.GetMigration(ctx, id)
	if err != nil {
		return nil, err
	}

	if record.Status == "APPLIED" {
		return nil, fmt.Errorf("migration %s is already applied", id)
	}
	if record.Status == "FAILED" {
		return record, nil
	}

	if err := c.removeStatusIndex(ctx, record); err != nil {
		return nil, err
	}

	record.Status = "FAILED"
	record.AppliedAt = time.Now().Unix()

	if err := c.store(ctx, record); err != nil {
		return nil, err
	}

	if err := ctx.GetStub().SetEvent("MigrationFailed", []byte(record.ID)); err != nil {
		return nil, fmt.Errorf("failed to emit event: %w", err)
	}

	return record, nil
}

func (c *Contract) ListMigrationsByStatus(ctx contractapi.TransactionContextInterface, status string) ([]*Migration, error) {
	if status == "" {
		status = "PENDING"
	}

	switch status {
	case "PENDING", "APPLIED", "FAILED":
	default:
		return nil, fmt.Errorf("invalid status: %s", status)
	}

	iter, err := ctx.GetStub().GetStateByPartialCompositeKey(keys.ObjectMigration, []string{"status", status})
	if err != nil {
		return nil, fmt.Errorf("failed to query migrations by status %s: %w", status, err)
	}
	defer func() { _ = iter.Close() }()

	records := make([]*Migration, 0)
	seen := make(map[string]struct{})

	for iter.HasNext() {
		response, err := iter.Next()
		if err != nil {
			return nil, fmt.Errorf("failed to read migration query result: %w", err)
		}

		_, attrs, err := ctx.GetStub().SplitCompositeKey(response.Key)
		if err != nil {
			return nil, fmt.Errorf("failed to split composite key: %w", err)
		}
		if len(attrs) < 3 {
			continue
		}

		id := attrs[2]
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}

		record, err := c.GetMigration(ctx, id)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}

	return records, nil
}

func (c *Contract) GetMigrationEndorsementPolicy(ctx contractapi.TransactionContextInterface, id string) ([]string, error) {
	if id == "" {
		return nil, fmt.Errorf("migration id is required")
	}

	if _, err := c.GetMigration(ctx, id); err != nil {
		return nil, err
	}

	return listEndorsementOrgs(ctx, migrationKey(id))
}

func (c *Contract) store(ctx contractapi.TransactionContextInterface, record *Migration) error {
	data, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("failed to marshal migration: %w", err)
	}

	key := migrationKey(record.ID)
	if err := ctx.GetStub().PutState(key, data); err != nil {
		return fmt.Errorf("failed to store migration: %w", err)
	}

	return c.putStatusIndex(ctx, record)
}

func migrationKey(id string) string {
	return keys.MakeKey(keys.ObjectMigration, id)
}

func (c *Contract) putStatusIndex(ctx contractapi.TransactionContextInterface, record *Migration) error {
	indexKey, err := ctx.GetStub().CreateCompositeKey(
		keys.ObjectMigration,
		[]string{"status", record.Status, record.ID},
	)
	if err != nil {
		return fmt.Errorf("failed to create status index: %w", err)
	}
	return ctx.GetStub().PutState(indexKey, []byte{0x00})
}

func (c *Contract) removeStatusIndex(ctx contractapi.TransactionContextInterface, record *Migration) error {
	indexKey, err := ctx.GetStub().CreateCompositeKey(
		keys.ObjectMigration,
		[]string{"status", record.Status, record.ID},
	)
	if err != nil {
		return fmt.Errorf("failed to create status index: %w", err)
	}
	return ctx.GetStub().DelState(indexKey)
}
