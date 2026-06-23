package gateway

type Option func(*Client)

func WithContractName(name string) Option {
	return func(c *Client) {
		c.cfg.ContractName = name
	}
}
