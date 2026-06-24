package sanctions

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type HTTPOracle struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewHTTPOracle(baseURL, apiKey string, client *http.Client) *HTTPOracle {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &HTTPOracle{
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		apiKey:     apiKey,
		httpClient: client,
	}
}

func (o *HTTPOracle) Check(ctx context.Context, req CheckRequest) (*CheckResult, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal sanctions request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/v1/check", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create sanctions request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if o.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+o.apiKey)
	}

	resp, err := o.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("sanctions oracle request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read sanctions response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("sanctions oracle returned status %d: %s", resp.StatusCode, string(body))
	}

	var oracleResp struct {
		Listed  bool `json:"listed"`
		Matched bool `json:"matched"`
	}
	if err := json.Unmarshal(body, &oracleResp); err != nil {
		return nil, fmt.Errorf("failed to parse sanctions response: %w", err)
	}

	return &CheckResult{
		Listed:  oracleResp.Listed,
		Matched: oracleResp.Matched,
	}, nil
}
