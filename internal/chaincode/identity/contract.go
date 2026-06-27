package identity

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/endorsement"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/keys"
)

type Contract struct {
	contractapi.Contract
}

func NewContract() *Contract {
	c := &Contract{}
	c.Name = "identity"
	return c
}

func (c *Contract) IssueIdentity(ctx contractapi.TransactionContextInterface, identityJSON string) error {
	var input identityInput
	if err := json.Unmarshal([]byte(identityJSON), &input); err != nil {
		return fmt.Errorf("invalid identity JSON: %w", err)
	}

	if err := input.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	if input.IssuedAt == 0 {
		input.IssuedAt = time.Now().Unix()
	}

	identity := input.toPublic()
	pii := input.toPII()

	if err := identity.Validate(); err != nil {
		return fmt.Errorf("identity validation failed: %w", err)
	}

	if err := pii.Validate(); err != nil {
		return fmt.Errorf("pii validation failed: %w", err)
	}

	piiData, err := json.Marshal(pii)
	if err != nil {
		return fmt.Errorf("failed to marshal PII: %w", err)
	}

	if err := ctx.GetStub().PutPrivateData(CollectionPII, identity.ID, piiData); err != nil {
		return fmt.Errorf("failed to store PII: %w", err)
	}

	data, err := json.Marshal(identity)
	if err != nil {
		return fmt.Errorf("failed to marshal identity: %w", err)
	}

	if err := ctx.GetStub().PutState(identity.ID, data); err != nil {
		return fmt.Errorf("failed to store identity: %w", err)
	}

	if err := c.putStatusIndex(ctx, &identity); err != nil {
		return fmt.Errorf("failed to index identity: %w", err)
	}

	if err := ctx.GetStub().SetEvent("IdentityIssued", []byte(identity.ID)); err != nil {
		return fmt.Errorf("failed to emit event: %w", err)
	}

	if endorsement.RequiresCrossBorder(input.Nationality, input.IssuingCountry) {
		if err := endorsement.ApplyCrossBorder(ctx, identity.ID); err != nil {
			return err
		}
	}

	return nil
}

func (c *Contract) GetIdentity(ctx contractapi.TransactionContextInterface, id string) (*Identity, error) {
	data, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, fmt.Errorf("failed to read identity %s: %w", id, err)
	}
	if data == nil {
		return nil, fmt.Errorf("%w: %s", ErrIdentityNotFound, id)
	}

	var identity Identity
	if err := json.Unmarshal(data, &identity); err != nil {
		return nil, fmt.Errorf("failed to unmarshal identity %s: %w", id, err)
	}

	return &identity, nil
}

func (c *Contract) GetIdentityPII(ctx contractapi.TransactionContextInterface, id string) (*IdentityPII, error) {
	data, err := ctx.GetStub().GetPrivateData(CollectionPII, id)
	if err != nil {
		return nil, fmt.Errorf("failed to read identity PII %s: %w", id, err)
	}
	if data == nil {
		return nil, fmt.Errorf("%w: %s", ErrIdentityNotFound, id)
	}

	var pii IdentityPII
	if err := json.Unmarshal(data, &pii); err != nil {
		return nil, fmt.Errorf("failed to unmarshal identity PII %s: %w", id, err)
	}

	return &pii, nil
}

func (c *Contract) GetIdentityEndorsementPolicy(ctx contractapi.TransactionContextInterface, id string) ([]string, error) {
	if id == "" {
		return nil, fmt.Errorf("identity id is required")
	}

	if _, err := c.GetIdentity(ctx, id); err != nil {
		return nil, err
	}

	return endorsement.ListOrgs(ctx, id)
}

func (c *Contract) SuspendIdentity(ctx contractapi.TransactionContextInterface, id string) error {
	identity, err := c.GetIdentity(ctx, id)
	if err != nil {
		return err
	}

	if err := c.removeStatusIndex(ctx, identity); err != nil {
		return fmt.Errorf("failed to remove status index: %w", err)
	}

	identity.Status = "SUSPENDED"
	identity.UpdatedAt = time.Now().Unix()

	data, err := json.Marshal(identity)
	if err != nil {
		return fmt.Errorf("failed to marshal identity: %w", err)
	}

	if err := ctx.GetStub().PutState(identity.ID, data); err != nil {
		return fmt.Errorf("failed to update identity: %w", err)
	}

	if err := c.putStatusIndex(ctx, identity); err != nil {
		return fmt.Errorf("failed to index identity: %w", err)
	}

	if err := ctx.GetStub().SetEvent("IdentitySuspended", []byte(identity.ID)); err != nil {
		return fmt.Errorf("failed to emit event: %w", err)
	}

	return nil
}

func (c *Contract) EraseIdentity(ctx contractapi.TransactionContextInterface, id string) error {
	identity, err := c.GetIdentity(ctx, id)
	if err != nil {
		return err
	}

	if err := c.removeStatusIndex(ctx, identity); err != nil {
		return fmt.Errorf("failed to remove status index: %w", err)
	}

	if err := ctx.GetStub().PurgePrivateData(CollectionPII, id); err != nil {
		return fmt.Errorf("failed to purge identity PII %s: %w", id, err)
	}

	identity.Status = "INACTIVE"
	identity.Nationality = ""
	identity.UpdatedAt = time.Now().Unix()

	data, err := json.Marshal(identity)
	if err != nil {
		return fmt.Errorf("failed to marshal identity: %w", err)
	}

	if err := ctx.GetStub().PutState(identity.ID, data); err != nil {
		return fmt.Errorf("failed to update identity: %w", err)
	}

	if err := c.putStatusIndex(ctx, identity); err != nil {
		return fmt.Errorf("failed to index identity: %w", err)
	}

	if err := ctx.GetStub().SetEvent("IdentityErased", []byte(identity.ID)); err != nil {
		return fmt.Errorf("failed to emit event: %w", err)
	}

	return nil
}

func (c *Contract) putStatusIndex(ctx contractapi.TransactionContextInterface, identity *Identity) error {
	indexKey, err := ctx.GetStub().CreateCompositeKey(
		keys.ObjectIdentity,
		[]string{"status", identity.Status, "country", identity.Nationality, "id", identity.ID},
	)
	if err != nil {
		return fmt.Errorf("failed to create composite key: %w", err)
	}

	return ctx.GetStub().PutState(indexKey, []byte(identity.ID))
}

func (c *Contract) removeStatusIndex(ctx contractapi.TransactionContextInterface, identity *Identity) error {
	indexKey, err := ctx.GetStub().CreateCompositeKey(
		keys.ObjectIdentity,
		[]string{"status", identity.Status, "country", identity.Nationality, "id", identity.ID},
	)
	if err != nil {
		return fmt.Errorf("failed to create composite key: %w", err)
	}

	return ctx.GetStub().DelState(indexKey)
}
