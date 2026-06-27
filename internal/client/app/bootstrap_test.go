package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	clientapp "github.com/0xJonaseb11/hyperIdentity/internal/client/app"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/metrics"
	"github.com/0xJonaseb11/hyperIdentity/pkg/config"
	"github.com/0xJonaseb11/hyperIdentity/pkg/redis"
)

func TestServicesReadyAndClose(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	redisClient, err := redis.NewClient(redis.Config{Addr: mr.Addr(), PoolSize: 5})
	require.NoError(t, err)

	mock := &gateway.MockContract{
		EvaluateFn: func(_ context.Context, name string, _ ...string) ([]byte, error) {
			if name == "GetIdentity" {
				return nil, errors.New("identity not found")
			}
			return nil, nil
		},
	}
	gwClient, err := gateway.NewClient(nil, gateway.Config{
		MSPID:        "Org1MSP",
		ChannelName:  "hyperidentity-channel",
		ContractName: "hyperidentity",
	}, gateway.WithContract(mock))
	require.NoError(t, err)

	services := &clientapp.Services{
		Redis:   redisClient,
		Gateway: gwClient,
	}

	ctx := context.Background()
	require.NoError(t, services.Ready(ctx))
	require.NoError(t, services.Close())
}

func TestServicesReadyFailures(t *testing.T) {
	ctx := context.Background()

	services := &clientapp.Services{}
	assert.Error(t, services.Ready(ctx))

	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	redisClient, err := redis.NewClient(redis.Config{Addr: mr.Addr(), PoolSize: 5})
	require.NoError(t, err)
	t.Cleanup(func() { _ = redisClient.Close() })

	services = &clientapp.Services{Redis: redisClient}
	assert.NoError(t, services.Ready(ctx))
}

func TestServicesStartMetricsServer(t *testing.T) {
	reg := metrics.NewRegistry()
	services := &clientapp.Services{
		Metrics: reg,
		Config: &config.Config{
			MetricsEnabled: false,
			MetricsPort:    9090,
		},
	}
	assert.Nil(t, services.StartMetricsServer(context.Background()))

	services.Config.MetricsEnabled = true
	server := services.StartMetricsServer(context.Background())
	require.NotNil(t, server)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	require.NoError(t, server.Shutdown(shutdownCtx))
}

func TestServicesCloseWithOrg2(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(mr.Close)

	redisClient, err := redis.NewClient(redis.Config{Addr: mr.Addr(), PoolSize: 5})
	require.NoError(t, err)

	mock := &gateway.MockContract{}
	gw1, err := gateway.NewClient(nil, gateway.Config{
		MSPID: "Org1MSP", ChannelName: "hyperidentity-channel", ContractName: "hyperidentity",
	}, gateway.WithContract(mock))
	require.NoError(t, err)
	gw2, err := gateway.NewClient(nil, gateway.Config{
		MSPID: "Org2MSP", ChannelName: "hyperidentity-channel", ContractName: "hyperidentity",
	}, gateway.WithContract(mock))
	require.NoError(t, err)

	services := &clientapp.Services{
		Redis:       redisClient,
		Gateway:     gw1,
		GatewayOrg2: gw2,
	}
	require.NoError(t, services.Close())
}
