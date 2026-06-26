package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/ipfs"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

type credentialRepoStub struct {
	issued *credential.Credential
}

func (s *credentialRepoStub) Get(_ context.Context, _ string) (*credential.Credential, error) {
	return s.issued, nil
}

func (s *credentialRepoStub) Issue(_ context.Context, item *credential.Credential) (*credential.Credential, error) {
	s.issued = item
	return item, nil
}

func (s *credentialRepoStub) GetBatchDisclosureProof(_ context.Context, batchID string, leafIndex int) (*credential.DisclosureProof, error) {
	return &credential.DisclosureProof{BatchID: batchID, LeafIndex: leafIndex}, nil
}

type ipfsStoreStub struct {
	stored *ipfs.StoredDocument
}

func (s *ipfsStoreStub) Put(_ context.Context, data []byte) (*ipfs.StoredDocument, error) {
	s.stored = &ipfs.StoredDocument{
		DocumentHash: "abc123",
		IPFSCID:      "QmTest",
		Size:         int64(len(data)),
	}
	return s.stored, nil
}

func TestCredentialService_IssueWithDocument(t *testing.T) {
	repo := &credentialRepoStub{}
	store := &ipfsStoreStub{}
	svc := service.NewCredentialService(repo, store)

	item := &credential.Credential{
		ID:        "cred-1",
		HolderDID: "did:hyperidentity:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		IssuerDID: "did:hyperidentity:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		Type:      "passport",
		Status:    "ACTIVE",
	}

	issued, err := svc.Issue(context.Background(), item, []byte("credential-payload"))
	require.NoError(t, err)
	assert.Equal(t, "abc123", issued.DocumentHash)
	assert.Equal(t, "QmTest", issued.IPFSCID)
}

func TestCredentialService_IssueWithDocumentWithoutIPFS(t *testing.T) {
	svc := service.NewCredentialService(&credentialRepoStub{}, nil)

	_, err := svc.Issue(context.Background(), &credential.Credential{ID: "cred-1"}, []byte("payload"))
	require.Error(t, err)
}
