//go:build fabric_integration

package fabric_integration_test

import (
	"context"
	"testing"

	"github.com/0xJonaseb11/hyperIdentity/internal/client/repository"
)

func TestGatewayEvaluatePing(t *testing.T) {
	contract := newGatewayContract(t)
	ctx := context.Background()

	_, err := contract.EvaluateTransaction(ctx, "GetIdentity", integrationDID)
	if err == nil {
		return
	}

	t.Logf("evaluate returned expected error for missing identity: %v", err)
}

func TestCredentialRepositoryGetMissing(t *testing.T) {
	repo := repository.NewFabricCredentialRepository(newGatewayContract(t))
	_, err := repo.Get(context.Background(), "missing-credential-id")
	if err == nil {
		t.Fatal("expected error for missing credential")
	}
}
