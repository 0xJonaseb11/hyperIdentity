package handler_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/0xJonaseb11/hyperIdentity/internal/api/handler"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/ipfs"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
)

type ipfsStoreStub struct{}

func (s *ipfsStoreStub) Put(_ context.Context, data []byte) (*ipfs.StoredDocument, error) {
	return &ipfs.StoredDocument{
		DocumentHash: "abc123",
		IPFSCID:      "QmStub",
		Size:         int64(len(data)),
	}, nil
}

func TestDocumentHandler_Store(t *testing.T) {
	h := handler.NewDocumentHandler(service.NewDocumentService(&ipfsStoreStub{}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/documents", bytes.NewReader([]byte("doc")))
	rec := httptest.NewRecorder()

	h.Store(rec, req)
	assert.Equal(t, http.StatusCreated, rec.Code)
}
