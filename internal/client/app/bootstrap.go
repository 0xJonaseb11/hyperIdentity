package app

import (
	"context"
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/client/gateway"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/repository"
	"github.com/0xJonaseb11/hyperIdentity/internal/client/service"
	"github.com/0xJonaseb11/hyperIdentity/pkg/config"
	"github.com/0xJonaseb11/hyperIdentity/pkg/fabric"
	"github.com/0xJonaseb11/hyperIdentity/pkg/redis"
)

type Services struct {
	Identity     *service.IdentityService
	Credential   *service.CredentialService
	Verification *service.VerificationService
	Gateway      *gateway.Client
	Redis        *redis.Client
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

	fabricCfg := fabric.GatewayConfig{
		MSPID:        cfg.Fabric.MSPID,
		CertPath:     cfg.Fabric.CertPath,
		KeyPath:      cfg.Fabric.KeyPath,
		TLSCertPath:  cfg.Fabric.TLSCertPath,
		PeerEndpoint: cfg.Fabric.PeerEndpoint,
		GatewayPeer:  cfg.Fabric.GatewayPeer,
		ChannelName:  cfg.Fabric.ChannelName,
		ContractName: cfg.Fabric.ContractName,
	}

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
		_ = gw.Close()
		_ = redisClient.Close()
		return nil, fmt.Errorf("failed to create gateway client: %w", err)
	}

	contract := gatewayClient.Contract()
	fabricIdentity := repository.NewFabricIdentityRepository(contract)
	cache := repository.NewRedisCache(redisClient)
	cachedIdentity := repository.NewCachedIdentityRepository(fabricIdentity, cache, cfg.CacheTTL)
	fabricCredential := repository.NewFabricCredentialRepository(contract)

	identitySvc := service.NewIdentityService(cachedIdentity)
	credentialSvc := service.NewCredentialService(fabricCredential)
	verificationSvc := service.NewVerificationService(identitySvc)

	return &Services{
		Identity:     identitySvc,
		Credential:   credentialSvc,
		Verification: verificationSvc,
		Gateway:      gatewayClient,
		Redis:        redisClient,
	}, nil
}

func (s *Services) Close() error {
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
