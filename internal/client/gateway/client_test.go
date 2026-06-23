package gateway_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
)

func TestClient_WithMockContract(t *testing.T) {
	mock := &gateway.MockContract{
		EvaluateFn: func(_ context.Context, name string, _ ...string) ([]byte, error) {
			if name == "GetIdentity" {
				return []byte(`{"id":"test"}`), nil
			}
			return nil, nil
		},
	}

	client, err := gateway.NewClient(nil, gateway.Config{
		MSPID:        "Org1MSP",
		ChannelName:  "hyperidentity-channel",
		ContractName: "hyperidentity",
	}, gateway.WithContract(mock))
	require.NoError(t, err)

	result, err := client.Contract().EvaluateTransaction(context.Background(), "GetIdentity", "test")
	require.NoError(t, err)
	require.JSONEq(t, `{"id":"test"}`, string(result))
}
