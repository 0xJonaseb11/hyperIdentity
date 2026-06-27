package endorsement

import (
	"fmt"

	"github.com/hyperledger/fabric-chaincode-go/v2/pkg/statebased"
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

const (
	Org1MSP = "Org1MSP"
	Org2MSP = "Org2MSP"
)

func RequiresCrossBorder(countryA, countryB string) bool {
	return countryA != "" && countryB != "" && countryA != countryB
}

func CrossBorderPolicy() ([]byte, error) {
	ep, err := statebased.NewStateEP(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create state endorsement policy: %w", err)
	}

	if err := ep.AddOrgs(statebased.RoleTypeMember, Org1MSP, Org2MSP); err != nil {
		return nil, fmt.Errorf("failed to add orgs to endorsement policy: %w", err)
	}

	policy, err := ep.Policy()
	if err != nil {
		return nil, fmt.Errorf("failed to build endorsement policy: %w", err)
	}

	return policy, nil
}

func ApplyCrossBorder(ctx contractapi.TransactionContextInterface, key string) error {
	policy, err := CrossBorderPolicy()
	if err != nil {
		return err
	}

	if err := ctx.GetStub().SetStateValidationParameter(key, policy); err != nil {
		return fmt.Errorf("failed to set state validation parameter for %s: %w", key, err)
	}

	return nil
}

func ListOrgs(ctx contractapi.TransactionContextInterface, key string) ([]string, error) {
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
