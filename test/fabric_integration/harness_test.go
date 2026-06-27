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
	return newGatewayContractFromFabric(t, loadConfig(t).Fabric)
}

func newGatewayContractFromFabric(t *testing.T, fabricCfg config.FabricConfig) gateway.Contract {
	t.Helper()

	connectCfg := fabric.GatewayConfigFrom(fabricCfg).ConnectConfig()
	connectCfg.Timeouts = fabric.TimeoutConfig{
		Evaluate: 5 * time.Second,
		Endorse:  15 * time.Second,
		Submit:   10 * time.Second,
	}

	gw, err := fabric.Connect(connectCfg)
	if err != nil {
		t.Skipf("fabric gateway unavailable: %v", err)
	}
	t.Cleanup(func() { _ = fabric.CloseGateway(gw) })

	client, err := gateway.NewClient(gw, gateway.Config{
		MSPID:        fabricCfg.MSPID,
		ChannelName:  fabricCfg.ChannelName,
		ContractName: fabricCfg.ContractName,
	})
	if err != nil {
		t.Fatalf("failed to create gateway client: %v", err)
	}

	return client.Contract()
}

func newOrg2GatewayContract(t *testing.T) gateway.Contract {
	t.Helper()

	cfg := loadConfig(t)
	if cfg.FabricOrg2 == nil {
		t.Skip("org2 fabric config not set")
	}

	return newGatewayContractFromFabric(t, *cfg.FabricOrg2)
}

func newMigrationRepository(t *testing.T) *repository.FabricMigrationRepository {
	t.Helper()
	return repository.NewFabricMigrationRepository(newGatewayContract(t))
}

func newOrg2MigrationRepository(t *testing.T) *repository.FabricMigrationRepository {
	t.Helper()
	return repository.NewFabricMigrationRepository(newOrg2GatewayContract(t))
}

type org1OnlyContract struct {
	gateway.Contract
}

func (c *org1OnlyContract) SubmitTransactionWithOrgs(ctx context.Context, _ []string, name string, args ...string) ([]byte, error) {
	return c.Contract.SubmitTransaction(ctx, name, args...)
}

func newOrg1OnlyMigrationRepository(t *testing.T) *repository.FabricMigrationRepository {
	t.Helper()
	return repository.NewFabricMigrationRepository(&org1OnlyContract{Contract: newGatewayContract(t)})
}

func newIdentityRepository(t *testing.T) *repository.FabricIdentityRepository {
	t.Helper()
	return repository.NewFabricIdentityRepository(newGatewayContract(t))
}
