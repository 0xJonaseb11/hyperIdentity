package identity_test

import (
	"testing"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/stretchr/testify/assert"
)

func TestIdentity_Validate(t *testing.T) {
	tests := []struct {
		name     string
		identity identity.Identity
		wantErr  bool
	}{
		{
			name: "valid identity",
			identity: identity.Identity{
				ID: "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				LegalName: identity.LegalName{
					GivenNames: []string{"Jane"},
					FamilyName: "Doe",
				},
				BirthDate:   631152000,
				Nationality: "US",
				Status:      "ACTIVE",
			},
			wantErr: false,
		},
		{
			name: "invalid did",
			identity: identity.Identity{
				ID:          "did:invalid",
				Nationality: "US",
				Status:      "ACTIVE",
			},
			wantErr: true,
		},
		{
			name: "invalid country",
			identity: identity.Identity{
				ID:          "did:hyperidentity:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
				Nationality: "XX",
				Status:      "ACTIVE",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.identity.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			assert.NoError(t, err)
		})
	}
}
