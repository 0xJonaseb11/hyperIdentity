package migration

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/keys"
)

type Contract struct {
	contractapi.Contract
}

func NewContract() *Contract {
	return &Contract{}
}

func (c *Contract) RegisterMigration(ctx contractapi.TransactionContextInterface, migrationJSON string) error {
	var record Migration
	if err := json.Unmarshal([]byte(migrationJSON), &record); err != nil {
		return fmt.Errorf("invalid migration JSON: %w", err)
	}

	if err := record.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	data, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("failed to marshal migration: %w", err)
	}

	key := keys.MakeKey(keys.ObjectMigration, record.ID)
	if err := ctx.GetStub().PutState(key, data); err != nil {
		return fmt.Errorf("failed to store migration: %w", err)
	}

	return nil
}
