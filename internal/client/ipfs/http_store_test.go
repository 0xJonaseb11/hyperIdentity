package ipfs_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/client/ipfs"
)

func TestHTTPStore_Put(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v0/add", r.URL.Path)
		assert.Contains(t, r.Header.Get("Content-Type"), "multipart/form-data")

		_ = json.NewEncoder(w).Encode(map[string]string{
			"Hash": "QmExampleCID",
			"Size": "12",
		})
	}))
	defer server.Close()

	store := ipfs.NewHTTPStore(server.URL, server.Client())
	doc, err := store.Put(context.Background(), []byte("credential-payload"))
	require.NoError(t, err)
	assert.Equal(t, "QmExampleCID", doc.IPFSCID)
	assert.NotEmpty(t, doc.DocumentHash)
	assert.Equal(t, int64(12), doc.Size)
}
