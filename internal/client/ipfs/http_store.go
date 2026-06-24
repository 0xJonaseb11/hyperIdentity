package ipfs

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

type HTTPStore struct {
	apiURL     string
	httpClient *http.Client
}

func NewHTTPStore(apiURL string, client *http.Client) *HTTPStore {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &HTTPStore{
		apiURL:     strings.TrimSuffix(apiURL, "/"),
		httpClient: client,
	}
}

func (s *HTTPStore) Put(ctx context.Context, data []byte) (*StoredDocument, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("document payload is empty")
	}

	sum := sha256.Sum256(data)
	documentHash := hex.EncodeToString(sum[:])

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "document")
	if err != nil {
		return nil, fmt.Errorf("failed to create multipart file: %w", err)
	}
	if _, err := part.Write(data); err != nil {
		return nil, fmt.Errorf("failed to write document bytes: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close multipart writer: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.apiURL+"/api/v0/add", body)
	if err != nil {
		return nil, fmt.Errorf("failed to create ipfs request: %w", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ipfs add request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read ipfs response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("ipfs add returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var addResp struct {
		Hash string `json:"Hash"`
		Size string `json:"Size"`
	}
	if err := json.Unmarshal(respBody, &addResp); err != nil {
		return nil, fmt.Errorf("failed to parse ipfs response: %w", err)
	}
	if addResp.Hash == "" {
		return nil, fmt.Errorf("ipfs response missing cid")
	}

	var size int64
	if addResp.Size != "" {
		_, _ = fmt.Sscanf(addResp.Size, "%d", &size)
	}

	return &StoredDocument{
		DocumentHash: documentHash,
		IPFSCID:      addResp.Hash,
		Size:         size,
	}, nil
}
