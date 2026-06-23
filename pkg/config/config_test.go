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

func TestLoadInvalidConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("port: 0"), 0o600))

	_, err := config.Load(path)
	assert.Error(t, err)
}
