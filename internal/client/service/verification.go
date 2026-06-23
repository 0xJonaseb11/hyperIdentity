package service

import (
	"context"
	"fmt"
	"time"

	"github.com/0xJonaseb11/hyperIdentity/internal/client/sanctions"
	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/metrics"
)

type VerificationResult struct {
	IdentityID     string `json:"identityId"`
	Verified       bool   `json:"verified"`
	SanctionsClear bool   `json:"sanctionsClear"`
	CheckedAt      int64  `json:"checkedAt"`
	CountryCode    string `json:"countryCode"`
}

type VerificationService struct {
	identity         *IdentityService
	sanctions        sanctions.Checker
	sanctionsEnabled bool
	metrics          *metrics.Registry
}

func NewVerificationService(
	identity *IdentityService,
	sanctionsChecker sanctions.Checker,
	sanctionsEnabled bool,
	metricsReg *metrics.Registry,
) *VerificationService {
	return &VerificationService{
		identity:         identity,
		sanctions:        sanctionsChecker,
		sanctionsEnabled: sanctionsEnabled,
		metrics:          metricsReg,
	}
}

func (s *VerificationService) Verify(ctx context.Context, identityID string) (*VerificationResult, error) {
	start := time.Now()

	identity, err := s.identity.Get(ctx, identityID)
	if err != nil {
		return nil, err
	}

	verified := identity.Status == "ACTIVE"
	sanctionsClear := true

	if s.sanctionsEnabled {
		if s.sanctions == nil {
			return nil, fmt.Errorf("sanctions checker not configured")
		}

		pii, err := s.identity.GetPII(ctx, identityID)
		if err != nil {
			return nil, fmt.Errorf("failed to load identity PII for sanctions check: %w", err)
		}

		check, err := s.sanctions.Check(ctx, sanctions.CheckRequest{
			GivenNames:  pii.LegalName.GivenNames,
			FamilyName:  pii.LegalName.FamilyName,
			CountryCode: identity.Nationality,
		})
		if err != nil {
			if s.metrics != nil {
				s.metrics.IncSanctionsCheck("error")
			}
			return nil, fmt.Errorf("sanctions check failed: %w", err)
		}

		sanctionsClear = !check.Listed
		if s.metrics != nil {
			if sanctionsClear {
				s.metrics.IncSanctionsCheck("clear")
			} else {
				s.metrics.IncSanctionsCheck("listed")
			}
		}
		verified = verified && sanctionsClear
	}

	if s.metrics != nil {
		s.metrics.ObserveVerifyDuration(identity.Nationality, time.Since(start).Seconds())
	}

	return &VerificationResult{
		IdentityID:     identity.ID,
		Verified:       verified,
		SanctionsClear: sanctionsClear,
		CheckedAt:      time.Now().Unix(),
		CountryCode:    identity.Nationality,
	}, nil
}
