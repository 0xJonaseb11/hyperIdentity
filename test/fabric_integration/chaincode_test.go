//go:build fabric_integration

package fabric_integration_test

import (
	"context"
	"testing"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
)

const integrationDID = "did:hyperidentity:eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee"

func TestChaincodeIssueAndGetIdentity(t *testing.T) {
	repo := newIdentityRepository(t)
	ctx := context.Background()

	input := &identity.IssueInput{
		ID: integrationDID,
		LegalName: identity.LegalName{
			GivenNames: []string{"Integration"},
			FamilyName: "Test",
		},
		BirthDate:   631152000,
		Nationality: "US",
		Status:      "ACTIVE",
	}

	issued, err := repo.Issue(ctx, input)
	if err != nil {
		t.Fatalf("issue identity: %v", err)
	}

	if issued.ID != integrationDID {
		t.Fatalf("expected id %s, got %s", integrationDID, issued.ID)
	}

	got, err := repo.Get(ctx, integrationDID)
	if err != nil {
		t.Fatalf("get identity: %v", err)
	}

	if got.Status != "ACTIVE" {
		t.Fatalf("expected ACTIVE status, got %s", got.Status)
	}
}
