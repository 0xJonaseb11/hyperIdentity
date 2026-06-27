package metrics_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/metrics"
)

func TestRegistryObserveAndHandler(t *testing.T) {
	reg := metrics.NewRegistry()
	reg.ObserveVerifyDuration("US", 0.25)
	reg.ObserveHTTP(http.MethodGet, "/health", http.StatusOK, 0.01)
	reg.IncSanctionsCheck("clear")

	rec := httptest.NewRecorder()
	handler := reg.InstrumentHandler("test", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	}))
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/identities", nil))
	assert.Equal(t, http.StatusCreated, rec.Code)

	metricsRec := httptest.NewRecorder()
	reg.Handler().ServeHTTP(metricsRec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body, err := io.ReadAll(metricsRec.Body)
	require.NoError(t, err)
	text := string(body)
	assert.Contains(t, text, "hyperidentity_verify_duration_seconds")
	assert.Contains(t, text, "hyperidentity_http_requests_total")
	assert.Contains(t, text, "hyperidentity_sanctions_checks_total")
	assert.True(t, strings.Contains(text, `method="POST"`) || strings.Contains(text, "POST"))
}
