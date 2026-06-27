package openapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/openapi"
)

func TestHandler_Spec(t *testing.T) {
	h := openapi.NewHandler()
	rec := httptest.NewRecorder()
	h.Spec(rec, httptest.NewRequest(http.MethodGet, "/api/openapi.yaml", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Header().Get("Content-Type"), "yaml")
	require.Contains(t, rec.Body.String(), "HyperIdentity API")
}

func TestHandler_UI(t *testing.T) {
	h := openapi.NewHandler()
	rec := httptest.NewRecorder()
	h.UI(rec, httptest.NewRequest(http.MethodGet, "/api/docs", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "swagger-ui")
}
