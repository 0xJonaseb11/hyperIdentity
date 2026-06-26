package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/handler"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

const testDID = "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

type identityRepoStub struct {
	item *identity.Identity
	pii  *identity.IdentityPII
}

func (s *identityRepoStub) Get(_ context.Context, _ string) (*identity.Identity, error) {
	return s.item, nil
}

func (s *identityRepoStub) GetPII(_ context.Context, _ string) (*identity.IdentityPII, error) {
	if s.pii != nil {
		return s.pii, nil
	}
	return &identity.IdentityPII{
		ID:        s.item.ID,
		LegalName: identity.LegalName{GivenNames: []string{"Jane"}, FamilyName: "Doe"},
		BirthDate: 631152000,
	}, nil
}

func (s *identityRepoStub) Issue(_ context.Context, input *identity.IssueInput) (*identity.Identity, error) {
	return &identity.Identity{
		ID:          input.ID,
		Nationality: input.Nationality,
		Status:      "ACTIVE",
	}, nil
}

func (s *identityRepoStub) Erase(_ context.Context, _ string) (*identity.Identity, error) {
	s.item = &identity.Identity{ID: testDID, Status: "INACTIVE"}
	return s.item, nil
}

func TestIdentityHandler_Erase(t *testing.T) {
	repo := &identityRepoStub{item: &identity.Identity{ID: testDID, Nationality: "US", Status: "ACTIVE"}}
	h := handler.NewIdentityHandler(service.NewIdentityService(repo))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/identities/"+testDID+"/erase", nil)
	req.SetPathValue("id", testDID)
	rec := httptest.NewRecorder()

	h.Erase(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestIdentityHandler_Get(t *testing.T) {
	repo := &identityRepoStub{item: &identity.Identity{ID: testDID, Nationality: "US", Status: "ACTIVE"}}
	h := handler.NewIdentityHandler(service.NewIdentityService(repo))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/identities/"+testDID, nil)
	req.SetPathValue("id", testDID)
	rec := httptest.NewRecorder()

	h.Get(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	data := resp["data"].(map[string]any)
	assert.Equal(t, testDID, data["id"])
}

func TestIdentityHandler_Issue(t *testing.T) {
	repo := &identityRepoStub{}
	h := handler.NewIdentityHandler(service.NewIdentityService(repo))

	body := `{
		"id":"` + testDID + `",
		"givenNames":["Jane"],
		"familyName":"Doe",
		"birthDate":631152000,
		"nationality":"US"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/identities", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.Issue(rec, req)
	assert.Equal(t, http.StatusCreated, rec.Code)
}
