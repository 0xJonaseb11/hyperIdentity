package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/pkg/config"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `port: 8080
redis_url: redis://localhost:6379
cache_ttl: 5m
max_connections: 100
timeout: 30s
sanctions_api_url: https://api.sanctions.example.com
fabric:
  msp_id: Org1MSP
  cert_path: /tmp/cert.pem
  key_path: /tmp/key.pem
  tls_cert_path: /tmp/tls.pem
  peer_endpoint: localhost:7051
  gateway_peer: peer0.org1.example.com
  channel_name: hyperidentity-channel
  contract_name: hyperidentity
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	cfg, err := config.Load(path)
	require.NoError(t, err)
	assert.Equal(t, 8080, cfg.Port)
	assert.Equal(t, 5*time.Minute, cfg.CacheTTL)
	assert.Equal(t, "Org1MSP", cfg.Fabric.MSPID)
}

func TestLoadFabricOrg2FromEnv(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `port: 8080
redis_url: redis://localhost:6379
cache_ttl: 5m
max_connections: 100
timeout: 30s
sanctions_api_url: https://api.sanctions.example.com
fabric:
  msp_id: Org1MSP
  cert_path: /tmp/cert.pem
  key_path: /tmp/key.pem
  tls_cert_path: /tmp/tls.pem
  peer_endpoint: localhost:7051
  gateway_peer: peer0.org1.example.com
  channel_name: hyperidentity-channel
  contract_name: hyperidentity
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	t.Setenv("FABRIC_ORG2_CERT_PATH", "/tmp/org2-cert.pem")
	t.Setenv("FABRIC_ORG2_KEY_PATH", "/tmp/org2-key.pem")
	t.Setenv("FABRIC_ORG2_TLS_CERT_PATH", "/tmp/org2-tls.pem")
	t.Setenv("FABRIC_ORG2_PEER_ENDPOINT", "localhost:9051")
	t.Setenv("FABRIC_ORG2_GATEWAY_PEER", "peer0.org2.example.com")

	cfg, err := config.Load(path)
	require.NoError(t, err)
	require.NotNil(t, cfg.FabricOrg2)
	assert.Equal(t, "Org2MSP", cfg.FabricOrg2.MSPID)
	assert.Equal(t, "hyperidentity-channel", cfg.FabricOrg2.ChannelName)
	assert.Equal(t, "hyperidentity", cfg.FabricOrg2.ContractName)
	assert.Equal(t, "localhost:9051", cfg.FabricOrg2.PeerEndpoint)
}

func TestLoadProductionCIConfig(t *testing.T) {
	wd, err := os.Getwd()
	require.NoError(t, err)
	path, err := filepath.Abs(filepath.Join(wd, "..", "..", "configs", "config.production-ci.yaml"))
	require.NoError(t, err)

	cfg, err := config.Load(path)
	require.NoError(t, err)
	require.NotNil(t, cfg.FabricOrg2)
	assert.Equal(t, "Org2MSP", cfg.FabricOrg2.MSPID)
	assert.Equal(t, "localhost:9051", cfg.FabricOrg2.PeerEndpoint)
	assert.Equal(t, "/fabric-crypto/org2/msp/signcerts/cert.pem", cfg.FabricOrg2.CertPath)
}

func TestLoadFabricHSMFromEnv(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := `port: 8080
redis_url: redis://localhost:6379
cache_ttl: 5m
max_connections: 100
timeout: 30s
sanctions_api_url: https://api.sanctions.example.com
fabric:
  msp_id: Org1MSP
  cert_path: /tmp/cert.pem
  key_path: /tmp/key.pem
  tls_cert_path: /tmp/tls.pem
  peer_endpoint: localhost:7051
  gateway_peer: peer0.org1.example.com
  channel_name: hyperidentity-channel
  contract_name: hyperidentity
`
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	t.Setenv("FABRIC_HSM_ENABLED", "true")
	t.Setenv("FABRIC_HSM_LIBRARY", "/usr/lib/libsofthsm2.so")
	t.Setenv("FABRIC_HSM_PIN", "1234")
	t.Setenv("FABRIC_HSM_TOKEN_LABEL", "hyperidentity")
	t.Setenv("FABRIC_HSM_KEY_LABEL", "gateway-key")

	cfg, err := config.Load(path)
	require.NoError(t, err)
	require.NotNil(t, cfg.Fabric.HSM)
	assert.True(t, cfg.Fabric.HSM.Enabled)
	assert.Equal(t, "/usr/lib/libsofthsm2.so", cfg.Fabric.HSM.LibraryPath)
	assert.Equal(t, "hyperidentity", cfg.Fabric.HSM.TokenLabel)
}

func TestLoadInvalidConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("port: 0"), 0o600))

	_, err := config.Load(path)
	assert.Error(t, err)
}
