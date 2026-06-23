package gateway

type Option func(*Client)

func WithContractName(name string) Option {
	return func(c *Client) {
		c.cfg.ContractName = name
	}
}

func WithContract(contract Contract) Option {
	return func(c *Client) {
		c.contract = contract
	}
}
