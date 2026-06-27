package fabric

import "github.com/0xJonaseb11/hyperIdentity/pkg/config"

func GatewayConfigFrom(cfg config.FabricConfig) GatewayConfig {
	var hsm *HSMConfig
	if cfg.HSM != nil {
		hsm = &HSMConfig{
			Enabled:     cfg.HSM.Enabled,
			LibraryPath: cfg.HSM.LibraryPath,
			Pin:         cfg.HSM.Pin,
			TokenLabel:  cfg.HSM.TokenLabel,
			KeyLabel:    cfg.HSM.KeyLabel,
		}
	}

	return GatewayConfig{
		MSPID:        cfg.MSPID,
		CertPath:     cfg.CertPath,
		KeyPath:      cfg.KeyPath,
		TLSCertPath:  cfg.TLSCertPath,
		PeerEndpoint: cfg.PeerEndpoint,
		GatewayPeer:  cfg.GatewayPeer,
		ChannelName:  cfg.ChannelName,
		ContractName: cfg.ContractName,
		HSM:          hsm,
	}
}
