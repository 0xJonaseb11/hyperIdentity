package gateway

import "context"

type Config struct {
	MSPID        string `yaml:"msp_id" validate:"required"`
	CryptoPath   string `yaml:"crypto_path" validate:"required"`
	ChannelName  string `yaml:"channel_name" validate:"required"`
	ContractName string `yaml:"contract_name" validate:"required"`
}

type Client struct {
	cfg Config
}

func NewClient(cfg Config, _ ...Option) (*Client, error) {
	return &Client{cfg: cfg}, nil
}

func (c *Client) MSPID() string {
	return c.cfg.MSPID
}

func (c *Client) ChannelName() string {
	return c.cfg.ChannelName
}

func (c *Client) Ping(ctx context.Context) error {
	return ctx.Err()
}
