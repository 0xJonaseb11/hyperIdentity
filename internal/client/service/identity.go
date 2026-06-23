package service

import (
	"context"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
)

type IdentityRepository interface {
	Get(ctx context.Context, id string) (*identity.Identity, error)
	Save(ctx context.Context, item *identity.Identity) error
}

type IdentityService struct {
	repo IdentityRepository
}

func NewIdentityService(repo IdentityRepository) *IdentityService {
	return &IdentityService{repo: repo}
}

func (s *IdentityService) Get(ctx context.Context, id string) (*identity.Identity, error) {
	return s.repo.Get(ctx, id)
}
