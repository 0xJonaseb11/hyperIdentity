package gateway_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
)

func TestClientPingNotFoundMeansReady(t *testing.T) {
	mock := &gateway.MockContract{
		EvaluateFn: func(_ context.Context, name string, _ ...string) ([]byte, error) {
			if name == "GetIdentity" {
				return nil, errors.New("identity not found: probe")
			}
			return nil, errors.New("unexpected")
		},
	}

	client, err := gateway.NewClient(nil, gateway.Config{
		MSPID:        "Org1MSP",
		ChannelName:  "hyperidentity-channel",
		ContractName: "hyperidentity",
	}, gateway.WithContract(mock))
	require.NoError(t, err)

	require.NoError(t, client.Ping(context.Background()))
}

func TestClientPingEvaluateAbortedMeansReachable(t *testing.T) {
	mock := &gateway.MockContract{
		EvaluateFn: func(_ context.Context, name string, _ ...string) ([]byte, error) {
			if name == "GetIdentity" {
				return nil, errors.New("evaluate GetIdentity: rpc error: code = Aborted desc = failed to evaluate transaction, see attached details for more info")
			}
			return nil, errors.New("unexpected")
		},
	}

	client, err := gateway.NewClient(nil, gateway.Config{
		MSPID:        "Org1MSP",
		ChannelName:  "hyperidentity-channel",
		ContractName: "hyperidentity",
	}, gateway.WithContract(mock))
	require.NoError(t, err)

	require.NoError(t, client.Ping(context.Background()))
}

func TestClientPingFailure(t *testing.T) {
	mock := &gateway.MockContract{
		EvaluateFn: func(context.Context, string, ...string) ([]byte, error) {
			return nil, errors.New("connection refused")
		},
	}

	client, err := gateway.NewClient(nil, gateway.Config{
		MSPID:        "Org1MSP",
		ChannelName:  "hyperidentity-channel",
		ContractName: "hyperidentity",
	}, gateway.WithContract(mock))
	require.NoError(t, err)

	assert.Error(t, client.Ping(context.Background()))
}

func TestClientNilGatewayClose(t *testing.T) {
	client, err := gateway.NewClient(nil, gateway.Config{
		MSPID:        "Org1MSP",
		ChannelName:  "hyperidentity-channel",
		ContractName: "hyperidentity",
	}, gateway.WithContract(&gateway.MockContract{}))
	require.NoError(t, err)
	require.NoError(t, client.Close())
	assert.Equal(t, "Org1MSP", client.MSPID())
	assert.Equal(t, "hyperidentity-channel", client.ChannelName())
}
