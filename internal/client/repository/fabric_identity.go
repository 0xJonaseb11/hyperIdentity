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

func (r *FabricIdentityRepository) GetPII(ctx context.Context, id string) (*identity.IdentityPII, error) {
	result, err := r.contract.EvaluateTransaction(ctx, "GetIdentityPII", id)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate GetIdentityPII for %s: %w", id, err)
	}

	var item identity.IdentityPII
	if err := json.Unmarshal(result, &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal identity PII %s: %w", id, err)
	}

	return &item, nil
}

func (r *FabricIdentityRepository) Issue(ctx context.Context, input *identity.IssueInput) (*identity.Identity, error) {
	if input == nil {
		return nil, fmt.Errorf("issue input is nil")
	}

	if err := input.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	payload, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal issue input: %w", err)
	}

	_, err = r.contract.SubmitTransaction(ctx, "IssueIdentity", string(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to submit IssueIdentity: %w", err)
	}

	return r.Get(ctx, input.ID)
}

func (r *FabricIdentityRepository) Erase(ctx context.Context, id string) (*identity.Identity, error) {
	_, err := r.contract.SubmitTransaction(ctx, "EraseIdentity", id)
	if err != nil {
		return nil, fmt.Errorf("failed to submit EraseIdentity for %s: %w", id, err)
	}

	return r.Get(ctx, id)
}
