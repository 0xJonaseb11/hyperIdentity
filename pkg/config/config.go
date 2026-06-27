package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"gopkg.in/yaml.v3"
)

type FabricConfig struct {
	MSPID        string     `yaml:"msp_id" validate:"required"`
	CertPath     string     `yaml:"cert_path" validate:"required"`
	KeyPath      string     `yaml:"key_path" validate:"required_without=HSM"`
	TLSCertPath  string     `yaml:"tls_cert_path" validate:"required"`
	PeerEndpoint string     `yaml:"peer_endpoint" validate:"required"`
	GatewayPeer  string     `yaml:"gateway_peer" validate:"required"`
	ChannelName  string     `yaml:"channel_name" validate:"required"`
	ContractName string     `yaml:"contract_name" validate:"required"`
	HSM          *HSMConfig `yaml:"hsm"`
}

type HSMConfig struct {
	Enabled     bool   `yaml:"enabled"`
	LibraryPath string `yaml:"library_path"`
	Pin         string `yaml:"pin"`
	TokenLabel  string `yaml:"token_label"`
	KeyLabel    string `yaml:"key_label"`
}

type Config struct {
	Port              int           `yaml:"port" validate:"required,min=1024,max=65535"`
	RedisURL          string        `yaml:"redis_url" validate:"required"`
	CacheTTL          time.Duration `yaml:"cache_ttl" validate:"required"`
	MaxConnections    int           `yaml:"max_connections" validate:"min=10"`
	Timeout           time.Duration `yaml:"timeout" validate:"required"`
	SanctionsAPIURL   string        `yaml:"sanctions_api_url" validate:"required,url"`
	SanctionsAPIKey   string        `yaml:"sanctions_api_key"`
	SanctionsEnabled  bool          `yaml:"sanctions_enabled"`
	SanctionsCacheTTL time.Duration `yaml:"sanctions_cache_ttl"`
	MetricsEnabled    bool          `yaml:"metrics_enabled"`
	MetricsPort       int           `yaml:"metrics_port" validate:"omitempty,min=1024,max=65535"`
	IPFSAPIURL        string        `yaml:"ipfs_api_url" validate:"omitempty,url"`
	IPFSEnabled       bool          `yaml:"ipfs_enabled"`
	APIKey            string        `yaml:"api_key"`
	RateLimitRPS      float64       `yaml:"rate_limit_rps"`
	Fabric            FabricConfig  `yaml:"fabric" validate:"required"`
	FabricOrg2        *FabricConfig `yaml:"fabric_org2"`
}

func Load(path string) (*Config, error) {
	clean := filepath.Clean(path)
	if strings.Contains(clean, "..") {
		return nil, fmt.Errorf("invalid config path: %s", path)
	}

	data, err := os.ReadFile(clean)
	if err != nil {
		return nil, fmt.Errorf("failed to read config %s: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	applyEnvOverrides(&cfg)

	if cfg.MaxConnections < 10 {
		cfg.MaxConnections = 10
	}
	if cfg.RateLimitRPS == 0 {
		cfg.RateLimitRPS = 100
	}
	if cfg.SanctionsCacheTTL == 0 {
		cfg.SanctionsCacheTTL = 24 * time.Hour
	}
	if cfg.MetricsEnabled && cfg.MetricsPort == 0 {
		cfg.MetricsPort = 9090
	}
	if cfg.IPFSAPIURL == "" {
		cfg.IPFSAPIURL = "http://127.0.0.1:5001"
	}

	validate := validator.New()
	if cfg.FabricOrg2 != nil {
		if err := validate.Struct(cfg.FabricOrg2); err != nil {
			return nil, fmt.Errorf("invalid fabric_org2 config: %w", err)
		}
	}
	if err := validate.Struct(&cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("API_PORT"); v != "" {
		var port int
		if _, err := fmt.Sscanf(v, "%d", &port); err == nil {
			cfg.Port = port
		}
	}
	if v := os.Getenv("REDIS_ADDR"); v != "" {
		cfg.RedisURL = "redis://" + v
	}
	if v := os.Getenv("FABRIC_MSP_ID"); v != "" {
		cfg.Fabric.MSPID = v
	}
	if v := os.Getenv("FABRIC_CHANNEL_NAME"); v != "" {
		cfg.Fabric.ChannelName = v
	}
	if v := os.Getenv("FABRIC_CONTRACT_NAME"); v != "" {
		cfg.Fabric.ContractName = v
	}
	if v := os.Getenv("FABRIC_CERT_PATH"); v != "" {
		cfg.Fabric.CertPath = v
	}
	if v := os.Getenv("FABRIC_KEY_PATH"); v != "" {
		cfg.Fabric.KeyPath = v
	}
	if v := os.Getenv("FABRIC_TLS_CERT_PATH"); v != "" {
		cfg.Fabric.TLSCertPath = v
	}
	if v := os.Getenv("FABRIC_PEER_ENDPOINT"); v != "" {
		cfg.Fabric.PeerEndpoint = v
	}
	if v := os.Getenv("FABRIC_GATEWAY_PEER"); v != "" {
		cfg.Fabric.GatewayPeer = v
	}
	if v := os.Getenv("API_KEY"); v != "" {
		cfg.APIKey = v
	}
	if v := os.Getenv("SANCTIONS_API_KEY"); v != "" {
		cfg.SanctionsAPIKey = v
	}
	if v := os.Getenv("METRICS_ENABLED"); v == "true" {
		cfg.MetricsEnabled = true
	}
	if v := os.Getenv("METRICS_PORT"); v != "" {
		var port int
		if _, err := fmt.Sscanf(v, "%d", &port); err == nil {
			cfg.MetricsPort = port
		}
	}
	if v := os.Getenv("IPFS_API_URL"); v != "" {
		cfg.IPFSAPIURL = v
	}
	if v := os.Getenv("IPFS_ENABLED"); v == "true" {
		cfg.IPFSEnabled = true
	}

	applyFabricOrg2EnvOverrides(cfg)
	applyFabricHSMEnvOverrides(&cfg.Fabric)
	if cfg.FabricOrg2 != nil {
		applyFabricHSMEnvOverrides(cfg.FabricOrg2, "FABRIC_ORG2_")
	}
}

func applyFabricHSMEnvOverrides(fabricCfg *FabricConfig, prefix ...string) {
	keyPrefix := "FABRIC_"
	if len(prefix) > 0 && prefix[0] != "" {
		keyPrefix = prefix[0]
	}

	enabled := os.Getenv(keyPrefix + "HSM_ENABLED") == "true"
	if !enabled && fabricCfg.HSM == nil {
		return
	}
	if fabricCfg.HSM == nil {
		fabricCfg.HSM = &HSMConfig{}
	}
	if enabled {
		fabricCfg.HSM.Enabled = true
	}
	if v := os.Getenv(keyPrefix + "HSM_LIBRARY"); v != "" {
		fabricCfg.HSM.LibraryPath = v
	}
	if v := os.Getenv(keyPrefix + "HSM_PIN"); v != "" {
		fabricCfg.HSM.Pin = v
	}
	if v := os.Getenv(keyPrefix + "HSM_TOKEN_LABEL"); v != "" {
		fabricCfg.HSM.TokenLabel = v
	}
	if v := os.Getenv(keyPrefix + "HSM_KEY_LABEL"); v != "" {
		fabricCfg.HSM.KeyLabel = v
	}
}

func applyFabricOrg2EnvOverrides(cfg *Config) {
	envKeys := []string{
		"FABRIC_ORG2_MSP_ID",
		"FABRIC_ORG2_CERT_PATH",
		"FABRIC_ORG2_KEY_PATH",
		"FABRIC_ORG2_TLS_CERT_PATH",
		"FABRIC_ORG2_PEER_ENDPOINT",
		"FABRIC_ORG2_GATEWAY_PEER",
		"FABRIC_ORG2_CHANNEL_NAME",
		"FABRIC_ORG2_CONTRACT_NAME",
	}

	anySet := false
	for _, key := range envKeys {
		if os.Getenv(key) != "" {
			anySet = true
			break
		}
	}

	if !anySet && cfg.FabricOrg2 == nil {
		return
	}

	if cfg.FabricOrg2 == nil {
		cfg.FabricOrg2 = &FabricConfig{}
	}

	org2 := cfg.FabricOrg2

	if v := os.Getenv("FABRIC_ORG2_MSP_ID"); v != "" {
		org2.MSPID = v
	} else if org2.MSPID == "" {
		org2.MSPID = "Org2MSP"
	}
	if v := os.Getenv("FABRIC_ORG2_CERT_PATH"); v != "" {
		org2.CertPath = v
	}
	if v := os.Getenv("FABRIC_ORG2_KEY_PATH"); v != "" {
		org2.KeyPath = v
	}
	if v := os.Getenv("FABRIC_ORG2_TLS_CERT_PATH"); v != "" {
		org2.TLSCertPath = v
	}
	if v := os.Getenv("FABRIC_ORG2_PEER_ENDPOINT"); v != "" {
		org2.PeerEndpoint = v
	}
	if v := os.Getenv("FABRIC_ORG2_GATEWAY_PEER"); v != "" {
		org2.GatewayPeer = v
	}
	if v := os.Getenv("FABRIC_ORG2_CHANNEL_NAME"); v != "" {
		org2.ChannelName = v
	} else if org2.ChannelName == "" {
		org2.ChannelName = cfg.Fabric.ChannelName
	}
	if v := os.Getenv("FABRIC_ORG2_CONTRACT_NAME"); v != "" {
		org2.ContractName = v
	} else if org2.ContractName == "" {
		org2.ContractName = cfg.Fabric.ContractName
	}
}
