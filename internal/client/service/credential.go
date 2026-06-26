package service

import (
	"context"
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/ipfs"
)

type CredentialRepository interface {
	Get(ctx context.Context, id string) (*credential.Credential, error)
	Issue(ctx context.Context, item *credential.Credential) (*credential.Credential, error)
	GetBatchDisclosureProof(ctx context.Context, batchID string, leafIndex int) (*credential.DisclosureProof, error)
}

type IssuedCredential struct {
	*credential.Credential
	IPFSCID string `json:"ipfsCid,omitempty"`
}

type CredentialService struct {
	repo      CredentialRepository
	documents ipfs.Store
}

func NewCredentialService(repo CredentialRepository, store ipfs.Store) *CredentialService {
	return &CredentialService{repo: repo, documents: store}
}

func (s *CredentialService) Get(ctx context.Context, id string) (*credential.Credential, error) {
	return s.repo.Get(ctx, id)
}

func (s *CredentialService) Issue(ctx context.Context, item *credential.Credential, document []byte) (*IssuedCredential, error) {
	if item == nil {
		return nil, fmt.Errorf("credential is nil")
	}

	var ipfsCID string
	if len(document) > 0 {
		if s.documents == nil {
			return nil, fmt.Errorf("document payload provided but ipfs is not configured")
		}

		stored, err := s.documents.Put(ctx, document)
		if err != nil {
			return nil, fmt.Errorf("failed to store credential document on ipfs: %w", err)
		}

		item.DocumentHash = stored.DocumentHash
		ipfsCID = stored.IPFSCID
	}

	issued, err := s.repo.Issue(ctx, item)
	if err != nil {
		return nil, err
	}

	return &IssuedCredential{
		Credential: issued,
		IPFSCID:    ipfsCID,
	}, nil
}

func (s *CredentialService) GetDisclosureProof(ctx context.Context, batchID string, leafIndex int) (*credential.DisclosureProof, error) {
	return s.repo.GetBatchDisclosureProof(ctx, batchID, leafIndex)
}
