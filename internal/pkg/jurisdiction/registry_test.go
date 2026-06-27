package jurisdiction_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/identity"
	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/jurisdiction"
)

func TestRegistry_Validate(t *testing.T) {
	reg := jurisdiction.NewRegistry(
		jurisdiction.NewStatusValidator("US"),
		jurisdiction.NewStatusValidator("GB"),
	)

	item := &identity.Identity{ID: "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Nationality: "US", Status: "ACTIVE"}
	results, err := reg.Validate(context.Background(), item, []string{"US", "GB", "XX"})
	require.NoError(t, err)
	require.Len(t, results, 3)
	assert.True(t, results[0].Valid)
	assert.True(t, results[1].Valid)
	assert.False(t, results[2].Valid)
}
