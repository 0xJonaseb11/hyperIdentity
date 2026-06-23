package migration

import (
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/validation"
)

type Migration struct {
	ID            string `json:"id"`
	IdentityDID   string `json:"identityDid"`
	SourceCountry string `json:"sourceCountry"`
	TargetCountry string `json:"targetCountry"`
	Version       string `json:"version"`
	Description   string `json:"description"`
	CreatedAt     int64  `json:"createdAt"`
	AppliedAt     int64  `json:"appliedAt"`
	Status        string `json:"status"`
}

func (m *Migration) Validate() error {
	if m.ID == "" {
		return fmt.Errorf("migration id is required")
	}
	if m.IdentityDID == "" {
		return fmt.Errorf("identity DID is required")
	}
	if m.Version == "" {
		return fmt.Errorf("migration version is required")
	}
	if !validation.IsCountryCode(m.SourceCountry) {
		return fmt.Errorf("invalid source country: %s", m.SourceCountry)
	}
	if !validation.IsCountryCode(m.TargetCountry) {
		return fmt.Errorf("invalid target country: %s", m.TargetCountry)
	}

	switch m.Status {
	case "PENDING", "APPLIED", "FAILED":
	default:
		return fmt.Errorf("invalid status: %s", m.Status)
	}

	return nil
}
