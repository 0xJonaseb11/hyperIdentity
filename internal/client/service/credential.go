package service

import (
	"context"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
)

type CredentialRepository interface {
	Get(ctx context.Context, id string) (*credential.Credential, error)
	Issue(ctx context.Context, item *credential.Credential) (*credential.Credential, error)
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

func (s *CredentialService) Issue(ctx context.Context, item *credential.Credential) (*credential.Credential, error) {
	return s.repo.Issue(ctx, item)
}
