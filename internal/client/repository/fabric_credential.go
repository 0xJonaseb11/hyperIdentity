package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
)

type FabricCredentialRepository struct {
	contract gateway.Contract
}

func NewFabricCredentialRepository(contract gateway.Contract) *FabricCredentialRepository {
	return &FabricCredentialRepository{contract: contract}
}

func (r *FabricCredentialRepository) Get(ctx context.Context, id string) (*credential.Credential, error) {
	result, err := r.contract.EvaluateTransaction(ctx, "GetCredential", id)
	if err != nil {
		return nil, fmt.Errorf("failed to evaluate GetCredential for %s: %w", id, err)
	}

	var item credential.Credential
	if err := json.Unmarshal(result, &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal credential %s: %w", id, err)
	}

	return &item, nil
}

func (r *FabricCredentialRepository) Save(ctx context.Context, item *credential.Credential) error {
	if item == nil {
		return fmt.Errorf("credential is nil")
	}

	payload, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("failed to marshal credential: %w", err)
	}

	_, err = r.contract.SubmitTransaction(ctx, "IssueCredential", string(payload))
	if err != nil {
		return fmt.Errorf("failed to submit IssueCredential: %w", err)
	}

	return nil
}
