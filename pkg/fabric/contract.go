package fabric

type ContractConfig struct {
	ChannelName  string `yaml:"channel_name" validate:"required"`
	ContractName string `yaml:"contract_name" validate:"required"`
}
