package credential

import (
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/validation"
)

type Credential struct {
	ID            string `json:"id" validate:"required"`
	HolderDID     string `json:"holderDid" validate:"required"`
	IssuerDID     string `json:"issuerDid" validate:"required"`
	Type          string `json:"type" validate:"required"`
	Status        string `json:"status" validate:"required,oneof=ACTIVE REVOKED EXPIRED"`
	IssuedAt      int64  `json:"issuedAt" validate:"required,min=0"`
	ExpiresAt     int64  `json:"expiresAt"`
	DocumentHash  string `json:"documentHash"`
	HolderCountry string `json:"holderCountry"`
	IssuerCountry string `json:"issuerCountry"`
}

type CredentialBatch struct {
	ID             string   `json:"id"`
	RootHash       string   `json:"rootHash"`
	Count          int      `json:"count"`
	IssuedAt       int64    `json:"issuedAt"`
	DocumentHashes []string `json:"documentHashes"`
}

type DisclosureProof struct {
	BatchID   string   `json:"batchId"`
	RootHash  string   `json:"rootHash"`
	Leaf      string   `json:"leaf"`
	Path      []string `json:"path"`
	LeafIndex int      `json:"leafIndex"`
}

func (c *Credential) Validate() error {
	if c.ID == "" {
		return fmt.Errorf("credential id is required")
	}
	if c.HolderDID == "" {
		return fmt.Errorf("holder DID is required")
	}
	if c.IssuerDID == "" {
		return fmt.Errorf("issuer DID is required")
	}

	switch c.Status {
	case "ACTIVE", "REVOKED", "EXPIRED":
	default:
		return fmt.Errorf("invalid status: %s", c.Status)
	}

	if c.HolderCountry != "" && !validation.IsCountryCode(c.HolderCountry) {
		return fmt.Errorf("invalid holder country: %s", c.HolderCountry)
	}
	if c.IssuerCountry != "" && !validation.IsCountryCode(c.IssuerCountry) {
		return fmt.Errorf("invalid issuer country: %s", c.IssuerCountry)
	}

	return nil
}
