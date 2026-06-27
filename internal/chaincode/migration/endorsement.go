package migration

import (
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/endorsement"
)

func requiresCrossBorderEndorsement(record *Migration) bool {
	return endorsement.RequiresCrossBorder(record.SourceCountry, record.TargetCountry)
}

func applyCrossBorderEndorsement(ctx contractapi.TransactionContextInterface, key string) error {
	return endorsement.ApplyCrossBorder(ctx, key)
}

func listEndorsementOrgs(ctx contractapi.TransactionContextInterface, key string) ([]string, error) {
	return endorsement.ListOrgs(ctx, key)
}
