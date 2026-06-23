//go:build fabric_integration

package fabric_integration_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/repository"
	"github.com/0xJonaseb11/hyperIdentity/pkg/config"
	"github.com/0xJonaseb11/hyperIdentity/pkg/fabric"
)

func loadConfig(t *testing.T) *config.Config {
	t.Helper()

	cfgPath := os.Getenv("CONFIG_PATH")
	if cfgPath == "" {
		cfgPath = "configs/config.yaml"
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Skipf("config unavailable: %v", err)
	}

	return cfg
}

func newGatewayContract(t *testing.T) gateway.Contract {
	t.Helper()

	cfg := loadConfig(t)

	connectCfg := fabric.ConnectConfig{
		MSPID:        cfg.Fabric.MSPID,
		CertPath:     cfg.Fabric.CertPath,
		KeyPath:      cfg.Fabric.KeyPath,
		TLSCertPath:  cfg.Fabric.TLSCertPath,
		PeerEndpoint: cfg.Fabric.PeerEndpoint,
		GatewayPeer:  cfg.Fabric.GatewayPeer,
		Timeouts: fabric.TimeoutConfig{
			Evaluate: 5 * time.Second,
			Endorse:  15 * time.Second,
			Submit:   10 * time.Second,
		},
	}

	_, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	gw, err := fabric.Connect(connectCfg)
	if err != nil {
		t.Skipf("fabric gateway unavailable: %v", err)
	}
	t.Cleanup(func() { _ = gw.Close() })

	client, err := gateway.NewClient(gw, gateway.Config{
		MSPID:        cfg.Fabric.MSPID,
		ChannelName:  cfg.Fabric.ChannelName,
		ContractName: cfg.Fabric.ContractName,
	})
	if err != nil {
		t.Fatalf("failed to create gateway client: %v", err)
	}

	return client.Contract()
}

func newIdentityRepository(t *testing.T) *repository.FabricIdentityRepository {
	t.Helper()
	return repository.NewFabricIdentityRepository(newGatewayContract(t))
}
