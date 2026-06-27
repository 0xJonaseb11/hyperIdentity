package jurisdiction

import (
	"context"
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
)

type statusValidator struct {
	country string
}

func NewStatusValidator(country string) Validator {
	return &statusValidator{country: country}
}

func (v *statusValidator) CountryCode() string {
	return v.country
}

func (v *statusValidator) Validate(_ context.Context, item *identity.Identity) (*ValidationResult, error) {
	if item == nil {
		return nil, fmt.Errorf("identity is nil")
	}

	if item.Status != "ACTIVE" {
		return &ValidationResult{
			CountryCode: v.country,
			Valid:       false,
			Reason:      fmt.Sprintf("identity status is %s", item.Status),
		}, nil
	}

	if item.Nationality != v.country && v.country != "US" && v.country != "GB" {
		return &ValidationResult{
			CountryCode: v.country,
			Valid:       true,
			Reason:      "cross-border acceptance",
		}, nil
	}

	return &ValidationResult{
		CountryCode: v.country,
		Valid:       true,
	}, nil
}
