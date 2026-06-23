package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
)

type FabricIdentityRepository struct {
	contract gateway.Contract
}

func NewFabricIdentityRepository(contract gateway.Contract) *FabricIdentityRepository {
	return &FabricIdentityRepository{contract: contract}
}

func (r *FabricIdentityRepository) Get(ctx context.Context, id string) (*identity.Identity, error) {
	result, err := r.contract.EvaluateTransaction(ctx, "GetIdentity", id)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate GetIdentity for %s: %w", id, err)
	}

	var item identity.Identity
	if err := json.Unmarshal(result, &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal identity %s: %w", id, err)
	}

	return &item, nil
}

func (r *FabricIdentityRepository) Save(ctx context.Context, item *identity.Identity) error {
	if item == nil {
		return fmt.Errorf("identity is nil")
	}

	payload, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("failed to marshal identity: %w", err)
	}

	_, err = r.contract.SubmitTransaction(ctx, "IssueIdentity", string(payload))
	if err != nil {
		return fmt.Errorf("failed to submit IssueIdentity: %w", err)
	}

	return nil
}
