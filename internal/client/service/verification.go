package service

import (
	"context"
	"time"
)

type VerificationResult struct {
	IdentityID  string `json:"identityId"`
	Verified    bool   `json:"verified"`
	CheckedAt   int64  `json:"checkedAt"`
	CountryCode string `json:"countryCode"`
}

type VerificationService struct {
	identity *IdentityService
}

func NewVerificationService(identity *IdentityService) *VerificationService {
	return &VerificationService{identity: identity}
}

func (s *VerificationService) Verify(ctx context.Context, identityID string) (*VerificationResult, error) {
	identity, err := s.identity.Get(ctx, identityID)
	if err != nil {
		return nil, err
	}

	return &VerificationResult{
		IdentityID:  identity.ID,
		Verified:    identity.Status == "ACTIVE",
		CheckedAt:   time.Now().Unix(),
		CountryCode: identity.Nationality,
	}, nil
}
