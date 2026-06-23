package repository

import (
	"context"
	"fmt"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
)

type CredentialStore interface {
	Get(ctx context.Context, id string) (*credential.Credential, error)
	Save(ctx context.Context, item *credential.Credential) error
}

type FabricCredentialRepository struct {
	store CredentialStore
}

func NewFabricCredentialRepository(store CredentialStore) *FabricCredentialRepository {
	return &FabricCredentialRepository{store: store}
}

func (r *FabricCredentialRepository) Get(ctx context.Context, id string) (*credential.Credential, error) {
	return r.store.Get(ctx, id)
}

func (r *FabricCredentialRepository) Save(ctx context.Context, item *credential.Credential) error {
	if item == nil {
		return fmt.Errorf("credential is nil")
	}
	return r.store.Save(ctx, item)
}
