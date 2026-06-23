package service

import (
	"context"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
)

type CredentialRepository interface {
	Get(ctx context.Context, id string) (*credential.Credential, error)
	Save(ctx context.Context, item *credential.Credential) error
}

type CredentialService struct {
	repo CredentialRepository
}

func NewCredentialService(repo CredentialRepository) *CredentialService {
	return &CredentialService{repo: repo}
}

func (s *CredentialService) Get(ctx context.Context, id string) (*credential.Credential, error) {
	return s.repo.Get(ctx, id)
}
