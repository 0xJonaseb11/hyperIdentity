package service

import (
	"context"

	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/jurisdiction"
)

type JurisdictionService struct {
	registry *jurisdiction.Registry
	identity *IdentityService
}

func NewJurisdictionService(registry *jurisdiction.Registry, identity *IdentityService) *JurisdictionService {
	return &JurisdictionService{registry: registry, identity: identity}
}

func (s *JurisdictionService) SupportedCountries() []string {
	return s.registry.SupportedCountries()
}

func (s *JurisdictionService) Validate(ctx context.Context, identityID string, countryCodes []string) ([]*jurisdiction.ValidationResult, error) {
	item, err := s.identity.Get(ctx, identityID)
	if err != nil {
		return nil, err
	}

	return s.registry.Validate(ctx, item, countryCodes)
}

func DefaultJurisdictionRegistry() *jurisdiction.Registry {
	return jurisdiction.NewRegistry(
		jurisdiction.NewStatusValidator("US"),
		jurisdiction.NewStatusValidator("GB"),
		jurisdiction.NewStatusValidator("DE"),
		jurisdiction.NewStatusValidator("FR"),
		jurisdiction.NewStatusValidator("AE"),
	)
}
