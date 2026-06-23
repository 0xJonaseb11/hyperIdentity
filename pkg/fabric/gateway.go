package fabric

type GatewayConfig struct {
	MSPID        string `yaml:"msp_id" validate:"required"`
	CryptoPath   string `yaml:"crypto_path" validate:"required"`
	ConnProfile  string `yaml:"connection_profile" validate:"required"`
	ChannelName  string `yaml:"channel_name" validate:"required"`
	ContractName string `yaml:"contract_name" validate:"required"`
}
