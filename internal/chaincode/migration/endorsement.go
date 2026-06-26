package migration

import (
	"fmt"

	"github.com/hyperledger/fabric-chaincode-go/v2/pkg/statebased"
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

const (
	org1MSP = "Org1MSP"
	org2MSP = "Org2MSP"
)

func requiresCrossBorderEndorsement(record *Migration) bool {
	return record.SourceCountry != record.TargetCountry
}

func crossBorderEndorsementPolicy() ([]byte, error) {
	ep, err := statebased.NewStateEP(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create state endorsement policy: %w", err)
	}

	if err := ep.AddOrgs(statebased.RoleTypeMember, org1MSP, org2MSP); err != nil {
		return nil, fmt.Errorf("failed to add orgs to endorsement policy: %w", err)
	}

	policy, err := ep.Policy()
	if err != nil {
		return nil, fmt.Errorf("failed to build endorsement policy: %w", err)
	}

	return policy, nil
}

func applyCrossBorderEndorsement(ctx contractapi.TransactionContextInterface, key string) error {
	policy, err := crossBorderEndorsementPolicy()
	if err != nil {
		return err
	}

	if err := ctx.GetStub().SetStateValidationParameter(key, policy); err != nil {
		return fmt.Errorf("failed to set state validation parameter for %s: %w", key, err)
	}

	return nil
}

func listEndorsementOrgs(ctx contractapi.TransactionContextInterface, key string) ([]string, error) {
	policy, err := ctx.GetStub().GetStateValidationParameter(key)
	if err != nil {
		return nil, fmt.Errorf("failed to read state validation parameter for %s: %w", key, err)
	}
	if len(policy) == 0 {
		return []string{}, nil
	}

	ep, err := statebased.NewStateEP(policy)
	if err != nil {
		return nil, fmt.Errorf("failed to parse endorsement policy for %s: %w", key, err)
	}

	return ep.ListOrgs(), nil
}
