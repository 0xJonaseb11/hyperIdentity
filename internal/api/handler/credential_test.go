package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/handler"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

type credentialRepoStub struct{}

func (s *credentialRepoStub) Get(_ context.Context, _ string) (*credential.Credential, error) {
	return &credential.Credential{ID: "cred-1", Status: "ACTIVE", Type: "passport"}, nil
}

func (s *credentialRepoStub) Issue(_ context.Context, item *credential.Credential) (*credential.Credential, error) {
	return item, nil
}

func (s *credentialRepoStub) GetBatchDisclosureProof(_ context.Context, batchID string, leafIndex int) (*credential.DisclosureProof, error) {
	return &credential.DisclosureProof{BatchID: batchID, LeafIndex: leafIndex, RootHash: "root"}, nil
}

func TestCredentialHandler_Issue(t *testing.T) {
	h := handler.NewCredentialHandler(service.NewCredentialService(&credentialRepoStub{}, nil))

	body := `{
		"id":"cred-1",
		"holderDid":"did:hyperidentity:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		"issuerDid":"did:hyperidentity:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		"type":"passport"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/credentials", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.Issue(rec, req)
	assert.Equal(t, http.StatusCreated, rec.Code)
}
