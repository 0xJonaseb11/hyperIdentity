package main

import (
	"fmt"
	"os"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/migration"
)

func main() {
	identityContract := identity.NewContract()
	chaincode, err := contractapi.NewChaincode(
		identityContract,
		credential.NewContract(),
		migration.NewContract(),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create chaincode: %v\n", err)
		os.Exit(1)
	}
	chaincode.DefaultContract = identityContract.GetName()

	if err := chaincode.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to start chaincode: %v\n", err)
		os.Exit(1)
	}
}
