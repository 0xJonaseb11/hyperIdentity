package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sampleRequest struct {
	Name string `json:"name" validate:"required"`
}

func TestDecodeJSON(t *testing.T) {
	body := bytes.NewBufferString(`{"name":"hyperidentity"}`)
	req := httptest.NewRequest(http.MethodPost, "/", body)

	var payload sampleRequest
	err := decodeJSON(req, &payload)
	require.NoError(t, err)
	assert.Equal(t, "hyperidentity", payload.Name)
}

func TestDecodeJSONValidationError(t *testing.T) {
	body := bytes.NewBufferString(`{"name":""}`)
	req := httptest.NewRequest(http.MethodPost, "/", body)

	var payload sampleRequest
	err := decodeJSON(req, &payload)
	assert.Error(t, err)
}
