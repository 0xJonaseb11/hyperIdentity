package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
)

type FabricIdentityRepository struct {
	contract   gateway.Contract
	submitOrgs []string
}

func NewFabricIdentityRepository(contract gateway.Contract, submitOrgs ...string) *FabricIdentityRepository {
	return &FabricIdentityRepository{contract: contract, submitOrgs: submitOrgs}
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

	if _, err = r.submitWrite(ctx, "IssueIdentity", string(payload)); err != nil {
		return nil, fmt.Errorf("failed to submit IssueIdentity: %w", err)
	}

	return r.Get(ctx, input.ID)
}

func (r *FabricIdentityRepository) Erase(ctx context.Context, id string) (*identity.Identity, error) {
	_, err := r.submitWithEndorsement(ctx, id, "EraseIdentity", id)
	if err != nil {
		return nil, fmt.Errorf("failed to submit EraseIdentity for %s: %w", id, err)
	}

	return r.Get(ctx, id)
}

func (r *FabricIdentityRepository) GetEndorsementPolicy(ctx context.Context, id string) ([]string, error) {
	result, err := r.contract.EvaluateTransaction(ctx, "GetIdentityEndorsementPolicy", id)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate GetIdentityEndorsementPolicy for %s: %w", id, err)
	}

	var orgs []string
	if err := json.Unmarshal(result, &orgs); err != nil {
		return nil, fmt.Errorf("failed to unmarshal endorsement policy for %s: %w", id, err)
	}

	return orgs, nil
}

func (r *FabricIdentityRepository) submitWithEndorsement(ctx context.Context, id, txName string, args ...string) ([]byte, error) {
	orgs, err := r.GetEndorsementPolicy(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve endorsement policy for %s: %w", id, err)
	}

	if len(orgs) == 0 {
		orgs = r.submitOrgs
	}

	if len(orgs) > 0 {
		return r.contract.SubmitTransactionWithOrgs(ctx, orgs, txName, args...)
	}

	return r.contract.SubmitTransaction(ctx, txName, args...)
}

func (r *FabricIdentityRepository) submitWrite(ctx context.Context, txName string, args ...string) ([]byte, error) {
	orgs := r.submitOrgs
	if len(orgs) > 0 {
		return r.contract.SubmitTransactionWithOrgs(ctx, orgs, txName, args...)
	}

	return r.contract.SubmitTransaction(ctx, txName, args...)
}
