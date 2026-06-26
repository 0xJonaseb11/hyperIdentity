package fabric_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/0xJonaseb11/hyperIdentity/pkg/config"
	"github.com/0xJonaseb11/hyperIdentity/pkg/fabric"
)

func TestGatewayConfigFrom(t *testing.T) {
	cfg := config.FabricConfig{
		MSPID:        "Org2MSP",
		CertPath:     "/tmp/cert.pem",
		KeyPath:      "/tmp/key",
		TLSCertPath:  "/tmp/tls.pem",
		PeerEndpoint: "localhost:9051",
		GatewayPeer:  "peer0.org2.example.com",
		ChannelName:  "hyperidentity-channel",
		ContractName: "hyperidentity",
	}

	gw := fabric.GatewayConfigFrom(cfg)
	assert.Equal(t, cfg.MSPID, gw.MSPID)
	assert.Equal(t, cfg.PeerEndpoint, gw.PeerEndpoint)
	assert.Equal(t, cfg.ChannelName, gw.ChannelName)
}
