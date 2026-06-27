package gateway

import (
	"context"
	"fmt"
	"strings"

	fabricclient "github.com/hyperledger/fabric-gateway/pkg/client"

	"github.com/0xJonaseb11/hyperIdentity/pkg/fabric"
)

const readinessProbeDID = "did:hyperidentity:0000000000000000000000000000000000000000000000000000000000000000"

type Config struct {
	MSPID        string `yaml:"msp_id" validate:"required"`
	ChannelName  string `yaml:"channel_name" validate:"required"`
	ContractName string `yaml:"contract_name" validate:"required"`
}

type Contract interface {
	EvaluateTransaction(ctx context.Context, name string, args ...string) ([]byte, error)
	SubmitTransaction(ctx context.Context, name string, args ...string) ([]byte, error)
	SubmitTransactionWithOrgs(ctx context.Context, orgs []string, name string, args ...string) ([]byte, error)
}

type gatewayContract struct {
	contract *fabricclient.Contract
}

func (c *gatewayContract) EvaluateTransaction(ctx context.Context, name string, args ...string) ([]byte, error) {
	result, err := c.contract.EvaluateTransaction(name, args...)
	if err != nil {
		return nil, formatFabricError(fmt.Sprintf("evaluate %s", name), err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (c *gatewayContract) SubmitTransaction(ctx context.Context, name string, args ...string) ([]byte, error) {
	return c.SubmitTransactionWithOrgs(ctx, nil, name, args...)
}

func (c *gatewayContract) SubmitTransactionWithOrgs(ctx context.Context, orgs []string, name string, args ...string) ([]byte, error) {
	opts := []fabricclient.ProposalOption{fabricclient.WithArguments(args...)}
	if len(orgs) > 0 {
		opts = append(opts, fabricclient.WithEndorsingOrganizations(orgs...))
	}

	result, err := c.contract.SubmitWithContext(ctx, name, opts...)
	if err != nil {
		return nil, formatFabricError(fmt.Sprintf("submit %s", name), err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

type Client struct {
	gateway  *fabricclient.Gateway
	contract Contract
	cfg      Config
}

func NewClient(gw *fabricclient.Gateway, cfg Config, opts ...Option) (*Client, error) {
	c := &Client{
		gateway: gw,
		cfg:     cfg,
	}

	for _, opt := range opts {
		opt(c)
	}

	if c.contract == nil {
		if gw == nil {
			return nil, fmt.Errorf("gateway is nil")
		}
		network := gw.GetNetwork(cfg.ChannelName)
		c.contract = &gatewayContract{contract: network.GetContract(cfg.ContractName)}
	}

	return c, nil
}

func (c *Client) Contract() Contract {
	return c.contract
}

func (c *Client) MSPID() string {
	return c.cfg.MSPID
}

func (c *Client) ChannelName() string {
	return c.cfg.ChannelName
}

func (c *Client) Close() error {
	if c.gateway == nil {
		return nil
	}
	return fabric.CloseGateway(c.gateway)
}

func (c *Client) Ping(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	_, err := c.contract.EvaluateTransaction(ctx, "GetIdentity", readinessProbeDID)
	if err == nil {
		return nil
	}
	if gatewayNotFound(err) {
		return nil
	}
	return fmt.Errorf("gateway ping failed: %w", err)
}

func gatewayNotFound(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "identity not found") ||
		strings.Contains(msg, "not found") ||
		strings.Contains(msg, "failed to evaluate transaction")
}
