package main

import (
	"testing"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/migration"
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

func TestNewChaincodeRegistersDistinctContracts(t *testing.T) {
	t.Helper()

	identityContract := identity.NewContract()
	credentialContract := credential.NewContract()
	migrationContract := migration.NewContract()

	for _, tc := range []struct {
		name     string
		expected string
	}{
		{name: "identity", expected: identityContract.GetName()},
		{name: "credential", expected: credentialContract.GetName()},
		{name: "migration", expected: migrationContract.GetName()},
	} {
		if tc.name != tc.expected {
			t.Fatalf("contract name mismatch for %s: got %q", tc.name, tc.expected)
		}
	}

	chaincode, err := contractapi.NewChaincode(
		identityContract,
		credentialContract,
		migrationContract,
	)
	if err != nil {
		t.Fatalf("NewChaincode: %v", err)
	}

	chaincode.DefaultContract = identityContract.GetName()
	if chaincode.DefaultContract != "identity" {
		t.Fatalf("expected default contract identity, got %q", chaincode.DefaultContract)
	}
}
