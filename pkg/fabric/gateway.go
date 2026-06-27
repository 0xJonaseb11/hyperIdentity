package fabric

type GatewayConfig struct {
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

func (g GatewayConfig) ConnectConfig() ConnectConfig {
	return ConnectConfig{
		MSPID:        g.MSPID,
		CertPath:     g.CertPath,
		KeyPath:      g.KeyPath,
		TLSCertPath:  g.TLSCertPath,
		PeerEndpoint: g.PeerEndpoint,
		GatewayPeer:  g.GatewayPeer,
		HSM:          g.HSM,
		Timeouts:     DefaultTimeouts(),
	}
}
