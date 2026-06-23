package credential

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

func (c *Contract) IssueCredential(ctx contractapi.TransactionContextInterface, credentialJSON string) error {
	var cred Credential
	if err := json.Unmarshal([]byte(credentialJSON), &cred); err != nil {
		return fmt.Errorf("invalid credential JSON: %w", err)
	}

	if err := cred.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	data, err := json.Marshal(cred)
	if err != nil {
		return fmt.Errorf("failed to marshal credential: %w", err)
	}

	if err := ctx.GetStub().PutState(cred.ID, data); err != nil {
		return fmt.Errorf("failed to store credential: %w", err)
	}

	if err := ctx.GetStub().SetEvent("CredentialIssued", []byte(cred.ID)); err != nil {
		return fmt.Errorf("failed to emit event: %w", err)
	}

	return nil
}

func (c *Contract) GetCredential(ctx contractapi.TransactionContextInterface, id string) (*Credential, error) {
	data, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, fmt.Errorf("failed to read credential %s: %w", id, err)
	}
	if data == nil {
		return nil, fmt.Errorf("credential %s not found", id)
	}

	var cred Credential
	if err := json.Unmarshal(data, &cred); err != nil {
		return nil, fmt.Errorf("failed to unmarshal credential %s: %w", id, err)
	}

	return &cred, nil
}
