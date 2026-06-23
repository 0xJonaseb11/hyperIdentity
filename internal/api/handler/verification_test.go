package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/handler"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

func TestVerificationHandler_Verify(t *testing.T) {
	repo := &identityRepoStub{item: &identity.Identity{ID: testDID, Nationality: "US", Status: "ACTIVE"}}
	identitySvc := service.NewIdentityService(repo)
	verifySvc := service.NewVerificationService(identitySvc, nil, false, nil)
	h := handler.NewVerificationHandler(verifySvc)

	body := `{"identityId":"` + testDID + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/verifications", strings.NewReader(body))
	rec := httptest.NewRecorder()

	h.Verify(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
}
