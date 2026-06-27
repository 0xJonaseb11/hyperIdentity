package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/endorsement"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/ipfs"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/repository"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/sanctions"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/metrics"
	"github.com/0xJonaseb11/hyperIdentity/pkg/config"
	"github.com/0xJonaseb11/hyperIdentity/pkg/fabric"
	"github.com/0xJonaseb11/hyperIdentity/pkg/redis"
)

type Services struct {
	Migration    *service.MigrationService
	Identity     *service.IdentityService
	Credential   *service.CredentialService
	Verification *service.VerificationService
	Document     *service.DocumentService
	Jurisdiction *service.JurisdictionService
	Gateway      *gateway.Client
	GatewayOrg2  *gateway.Client
	Redis        *redis.Client
	Metrics      *metrics.Registry
	Config       *config.Config
}

type Options struct {
	ConfigPath string
}

func Bootstrap(ctx context.Context, opts Options) (*Services, error) {
	cfgPath := opts.ConfigPath
	if cfgPath == "" {
		cfgPath = "configs/config.yaml"
	}

	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	redisCfg, err := redis.ParseRedisURL(cfg.RedisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse redis url: %w", err)
	}
	redisCfg.PoolSize = cfg.MaxConnections

	redisClient, err := redis.NewClient(redisCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create redis client: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()
	if err := redisClient.Ping(pingCtx); err != nil {
		_ = redisClient.Close()
		return nil, fmt.Errorf("redis unavailable: %w", err)
	}

	fabricCfg := fabric.GatewayConfigFrom(cfg.Fabric)

	gw, err := fabric.Connect(fabricCfg.ConnectConfig())
	if err != nil {
		_ = redisClient.Close()
		return nil, fmt.Errorf("failed to connect fabric gateway: %w", err)
	}

	gatewayClient, err := gateway.NewClient(gw, gateway.Config{
		MSPID:        cfg.Fabric.MSPID,
		ChannelName:  cfg.Fabric.ChannelName,
		ContractName: cfg.Fabric.ContractName,
	})
	if err != nil {
		_ = fabric.CloseGateway(gw)
		_ = redisClient.Close()
		return nil, fmt.Errorf("failed to create gateway client: %w", err)
	}

	contract := gatewayClient.Contract()

	var fabricIdentity *repository.FabricIdentityRepository
	if cfg.FabricOrg2 != nil {
		fabricIdentity = repository.NewFabricIdentityRepository(
			contract,
			endorsement.Org1MSP,
			endorsement.Org2MSP,
		)
	} else {
		fabricIdentity = repository.NewFabricIdentityRepository(contract)
	}
	cache := repository.NewRedisCache(redisClient)
	cachedIdentity := repository.NewCachedIdentityRepository(fabricIdentity, cache, cfg.CacheTTL)
	fabricCredential := repository.NewFabricCredentialRepository(contract)
	fabricMigration := repository.NewFabricMigrationRepository(contract)

	metricsReg := metrics.NewRegistry()

	var sanctionsChecker sanctions.Checker
	if cfg.SanctionsEnabled {
		oracle := sanctions.NewHTTPOracle(cfg.SanctionsAPIURL, cfg.SanctionsAPIKey, nil)
		sanctionsChecker = sanctions.NewCachedChecker(oracle, redisClient, cfg.SanctionsCacheTTL)
	}

	var docStore ipfs.Store
	var documentSvc *service.DocumentService
	if cfg.IPFSEnabled {
		docStore = ipfs.NewHTTPStore(cfg.IPFSAPIURL, nil)
		documentSvc = service.NewDocumentService(docStore)
	}

	identitySvc := service.NewIdentityService(cachedIdentity)
	jurisdictionSvc := service.NewJurisdictionService(service.DefaultJurisdictionRegistry(), identitySvc)
	credentialSvc := service.NewCredentialService(fabricCredential, docStore)
	migrationSvc := service.NewMigrationService(fabricMigration)
	verificationSvc := service.NewVerificationService(
		identitySvc,
		sanctionsChecker,
		cfg.SanctionsEnabled,
		metricsReg,
	)

	var gatewayOrg2 *gateway.Client
	if cfg.FabricOrg2 != nil {
		org2Fabric := fabric.GatewayConfigFrom(*cfg.FabricOrg2)
		gw2, err := fabric.Connect(org2Fabric.ConnectConfig())
		if err != nil {
			_ = gatewayClient.Close()
			_ = redisClient.Close()
			return nil, fmt.Errorf("failed to connect org2 fabric gateway: %w", err)
		}

		gatewayOrg2, err = gateway.NewClient(gw2, gateway.Config{
			MSPID:        cfg.FabricOrg2.MSPID,
			ChannelName:  cfg.FabricOrg2.ChannelName,
			ContractName: cfg.FabricOrg2.ContractName,
		})
		if err != nil {
			_ = fabric.CloseGateway(gw2)
			_ = gatewayClient.Close()
			_ = redisClient.Close()
			return nil, fmt.Errorf("failed to create org2 gateway client: %w", err)
		}
	}

	return &Services{
		Migration:    migrationSvc,
		Identity:     identitySvc,
		Jurisdiction: jurisdictionSvc,
		Credential:   credentialSvc,
		Verification: verificationSvc,
		Document:     documentSvc,
		Gateway:      gatewayClient,
		GatewayOrg2:  gatewayOrg2,
		Redis:        redisClient,
		Metrics:      metricsReg,
		Config:       cfg,
	}, nil
}

func (s *Services) Close() error {
	if s.GatewayOrg2 != nil {
		if err := s.GatewayOrg2.Close(); err != nil {
			return err
		}
	}
	if s.Gateway != nil {
		if err := s.Gateway.Close(); err != nil {
			return err
		}
	}
	if s.Redis != nil {
		return s.Redis.Close()
	}
	return nil
}

func (s *Services) Ready(ctx context.Context) error {
	if s.Redis == nil {
		return fmt.Errorf("redis client not initialized")
	}
	return s.Redis.Ping(ctx)
}

func (s *Services) StartMetricsServer(_ context.Context) *http.Server {
	if s.Config == nil || !s.Config.MetricsEnabled || s.Metrics == nil {
		return nil
	}

	mux := http.NewServeMux()
	mux.Handle("GET /metrics", s.Metrics.Handler())

	server := &http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", s.Config.MetricsPort),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("metrics server failed: %v\n", err)
		}
	}()

	return server
}
