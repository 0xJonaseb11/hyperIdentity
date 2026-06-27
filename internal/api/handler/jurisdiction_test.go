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
	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/jurisdiction"
)

func TestJurisdictionHandler_List(t *testing.T) {
	reg := jurisdiction.NewRegistry(jurisdiction.NewStatusValidator("US"))
	svc := service.NewJurisdictionService(reg, service.NewIdentityService(&identityRepoStub{}))
	h := handler.NewJurisdictionHandler(svc)

	rec := httptest.NewRecorder()
	h.List(rec, httptest.NewRequest(http.MethodGet, "/api/v1/jurisdictions", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestJurisdictionHandler_Validate(t *testing.T) {
	reg := jurisdiction.NewRegistry(jurisdiction.NewStatusValidator("US"))
	repo := &identityRepoStub{item: &identity.Identity{ID: testDID, Nationality: "US", Status: "ACTIVE"}}
	svc := service.NewJurisdictionService(reg, service.NewIdentityService(repo))
	h := handler.NewJurisdictionHandler(svc)

	body := `{"identityId":"` + testDID + `","countryCodes":["US"]}`
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/jurisdictions/validate", strings.NewReader(body))
	h.Validate(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)
}
