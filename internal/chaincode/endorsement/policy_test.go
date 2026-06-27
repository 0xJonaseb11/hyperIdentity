package endorsement_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/endorsement"
)

func TestRequiresCrossBorder(t *testing.T) {
	assert.True(t, endorsement.RequiresCrossBorder("US", "GB"))
	assert.False(t, endorsement.RequiresCrossBorder("US", "US"))
	assert.False(t, endorsement.RequiresCrossBorder("", "GB"))
}

func TestCrossBorderPolicy(t *testing.T) {
	policy, err := endorsement.CrossBorderPolicy()
	require.NoError(t, err)
	assert.NotEmpty(t, policy)
}
