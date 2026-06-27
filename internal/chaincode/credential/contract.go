package credential

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/endorsement"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/keys"
	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/crypto"
)

type Contract struct {
	contractapi.Contract
}

func NewContract() *Contract {
	c := &Contract{}
	c.Name = "credential"
	return c
}

func (c *Contract) IssueCredential(ctx contractapi.TransactionContextInterface, credentialJSON string) error {
	var cred Credential
	if err := json.Unmarshal([]byte(credentialJSON), &cred); err != nil {
		return fmt.Errorf("invalid credential JSON: %w", err)
	}

	return c.issueOne(ctx, &cred)
}

func (c *Contract) IssueCredentialBatch(ctx contractapi.TransactionContextInterface, credentialsJSON string) (*CredentialBatch, error) {
	var creds []Credential
	if err := json.Unmarshal([]byte(credentialsJSON), &creds); err != nil {
		return nil, fmt.Errorf("invalid credentials JSON: %w", err)
	}

	if len(creds) == 0 {
		return nil, fmt.Errorf("empty credential batch")
	}

	hashes := make([]string, 0, len(creds))
	for i := range creds {
		if creds[i].IssuedAt == 0 {
			creds[i].IssuedAt = time.Now().Unix()
		}
		if err := c.issueOne(ctx, &creds[i]); err != nil {
			return nil, fmt.Errorf("failed to issue credential %s: %w", creds[i].ID, err)
		}
		hashes = append(hashes, creds[i].DocumentHash)
	}

	root, err := crypto.MerkleRoot(hashes)
	if err != nil {
		return nil, fmt.Errorf("failed to compute merkle root: %w", err)
	}

	batch := CredentialBatch{
		ID:             keys.MakeKey("batch", root),
		RootHash:       root,
		Count:          len(creds),
		IssuedAt:       time.Now().Unix(),
		DocumentHashes: hashes,
	}

	data, err := json.Marshal(batch)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal batch: %w", err)
	}

	if err := ctx.GetStub().PutState(batch.ID, data); err != nil {
		return nil, fmt.Errorf("failed to store batch: %w", err)
	}

	if err := ctx.GetStub().SetEvent("CredentialBatchIssued", []byte(batch.ID)); err != nil {
		return nil, fmt.Errorf("failed to emit event: %w", err)
	}

	return &batch, nil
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

func (c *Contract) GetCredentialEndorsementPolicy(ctx contractapi.TransactionContextInterface, id string) ([]string, error) {
	if id == "" {
		return nil, fmt.Errorf("credential id is required")
	}

	if _, err := c.GetCredential(ctx, id); err != nil {
		return nil, err
	}

	return endorsement.ListOrgs(ctx, id)
}

func (c *Contract) GetCredentialBatch(ctx contractapi.TransactionContextInterface, batchID string) (*CredentialBatch, error) {
	if batchID == "" {
		return nil, fmt.Errorf("batch id is required")
	}

	data, err := ctx.GetStub().GetState(batchID)
	if err != nil {
		return nil, fmt.Errorf("failed to read batch %s: %w", batchID, err)
	}
	if data == nil {
		return nil, fmt.Errorf("batch %s not found", batchID)
	}

	var batch CredentialBatch
	if err := json.Unmarshal(data, &batch); err != nil {
		return nil, fmt.Errorf("failed to unmarshal batch %s: %w", batchID, err)
	}

	return &batch, nil
}

func (c *Contract) GetBatchDisclosureProof(ctx contractapi.TransactionContextInterface, batchID string, leafIndex int) (*DisclosureProof, error) {
	batch, err := c.GetCredentialBatch(ctx, batchID)
	if err != nil {
		return nil, err
	}

	if len(batch.DocumentHashes) == 0 {
		return nil, fmt.Errorf("batch %s has no document hashes", batchID)
	}

	leaf, path, root, err := crypto.MerkleProof(batch.DocumentHashes, leafIndex)
	if err != nil {
		return nil, fmt.Errorf("failed to build merkle proof for batch %s: %w", batchID, err)
	}

	if root != batch.RootHash {
		return nil, fmt.Errorf("merkle root mismatch for batch %s", batchID)
	}

	return &DisclosureProof{
		BatchID:   batch.ID,
		RootHash:  batch.RootHash,
		Leaf:      leaf,
		Path:      path,
		LeafIndex: leafIndex,
	}, nil
}

func (c *Contract) issueOne(ctx contractapi.TransactionContextInterface, cred *Credential) error {
	if err := cred.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	if cred.DocumentHash == "" {
		cred.DocumentHash = crypto.HashSHA256([]byte(cred.ID))
	}

	data, err := json.Marshal(cred)
	if err != nil {
		return fmt.Errorf("failed to marshal credential: %w", err)
	}

	if err := ctx.GetStub().PutState(cred.ID, data); err != nil {
		return fmt.Errorf("failed to store credential: %w", err)
	}

	indexKey, err := ctx.GetStub().CreateCompositeKey(
		keys.ObjectCredential,
		[]string{"issuer", cred.IssuerDID, "status", cred.Status, "id", cred.ID},
	)
	if err != nil {
		return fmt.Errorf("failed to create composite key: %w", err)
	}

	if err := ctx.GetStub().PutState(indexKey, []byte(cred.ID)); err != nil {
		return fmt.Errorf("failed to store credential index: %w", err)
	}

	if err := ctx.GetStub().SetEvent("CredentialIssued", []byte(cred.ID)); err != nil {
		return fmt.Errorf("failed to emit event: %w", err)
	}

	if endorsement.RequiresCrossBorder(cred.IssuerCountry, cred.HolderCountry) {
		if err := endorsement.ApplyCrossBorder(ctx, cred.ID); err != nil {
			return err
		}
	}

	return nil
}
