package identity

import (
	"fmt"
	"regexp"

	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/validation"
)

var didPattern = regexp.MustCompile(`^did:hyperidentity:[a-f0-9]{64}$`)

func (i *Identity) Validate() error {
	if !didPattern.MatchString(i.ID) {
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
