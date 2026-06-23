package identity

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

type Contract struct {
	contractapi.Contract
}

func NewContract() *Contract {
	return &Contract{}
}

func (c *Contract) IssueIdentity(ctx contractapi.TransactionContextInterface, identityJSON string) error {
	var identity Identity
	if err := json.Unmarshal([]byte(identityJSON), &identity); err != nil {
		return fmt.Errorf("invalid identity JSON: %w", err)
	}

	if err := identity.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	data, err := json.Marshal(identity)
	if err != nil {
		return fmt.Errorf("failed to marshal identity: %w", err)
	}

	if err := ctx.GetStub().PutState(identity.ID, data); err != nil {
		return fmt.Errorf("failed to store identity: %w", err)
	}

	if err := ctx.GetStub().SetEvent("IdentityIssued", []byte(identity.ID)); err != nil {
		return fmt.Errorf("failed to emit event: %w", err)
	}

	return nil
}

func (c *Contract) GetIdentity(ctx contractapi.TransactionContextInterface, id string) (*Identity, error) {
	data, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, fmt.Errorf("failed to read identity %s: %w", id, err)
	}
	if data == nil {
		return nil, fmt.Errorf("identity %s not found", id)
	}

	var identity Identity
	if err := json.Unmarshal(data, &identity); err != nil {
		return nil, fmt.Errorf("failed to unmarshal identity %s: %w", id, err)
	}

	return &identity, nil
}
