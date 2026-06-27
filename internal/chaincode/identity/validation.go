package identity

import (
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/validation"
)

func (in *identityInput) Validate() error {
	if !validation.IsDID(in.ID) {
		return fmt.Errorf("invalid DID format: %s", in.ID)
	}

	if !validation.IsCountryCode(in.Nationality) {
		return fmt.Errorf("invalid nationality code: %s", in.Nationality)
	}

	if in.IssuingCountry == "" {
		in.IssuingCountry = in.Nationality
	}
	if !validation.IsCountryCode(in.IssuingCountry) {
		return fmt.Errorf("invalid issuing country code: %s", in.IssuingCountry)
	}

	if in.LegalName.FamilyName == "" || len(in.LegalName.GivenNames) == 0 {
		return fmt.Errorf("legal name is required")
	}

	if in.BirthDate < 0 {
		return fmt.Errorf("invalid birth date")
	}

	switch in.Status {
	case "ACTIVE", "SUSPENDED", "INACTIVE":
	case "":
		in.Status = "ACTIVE"
	default:
		return fmt.Errorf("invalid status: %s", in.Status)
	}

	return nil
}

func (i *Identity) Validate() error {
	if !validation.IsDID(i.ID) {
		return fmt.Errorf("invalid DID format: %s", i.ID)
	}

	if !validation.IsCountryCode(i.Nationality) {
		return fmt.Errorf("invalid nationality code: %s", i.Nationality)
	}

	switch i.Status {
	case "ACTIVE", "SUSPENDED", "INACTIVE":
	default:
		return fmt.Errorf("invalid status: %s", i.Status)
	}

	return nil
}

func (p *IdentityPII) Validate() error {
	if !validation.IsDID(p.ID) {
		return fmt.Errorf("invalid DID format: %s", p.ID)
	}

	if p.LegalName.FamilyName == "" || len(p.LegalName.GivenNames) == 0 {
		return fmt.Errorf("legal name is required")
	}

	if p.BirthDate < 0 {
		return fmt.Errorf("invalid birth date")
	}

	return nil
}
