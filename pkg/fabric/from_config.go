package fabric

import "github.com/0xJonaseb11/hyperIdentity/pkg/config"

func GatewayConfigFrom(cfg config.FabricConfig) GatewayConfig {
	return GatewayConfig{
		MSPID:        cfg.MSPID,
		CertPath:     cfg.CertPath,
		KeyPath:      cfg.KeyPath,
		TLSCertPath:  cfg.TLSCertPath,
		PeerEndpoint: cfg.PeerEndpoint,
		GatewayPeer:  cfg.GatewayPeer,
		ChannelName:  cfg.ChannelName,
		ContractName: cfg.ContractName,
	}
}
