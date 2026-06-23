package credential_test

import (
	"testing"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/credential"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMerkleRoot(t *testing.T) {
	root, err := credential.MerkleRoot([]string{"a", "b", "c"})
	require.NoError(t, err)
	assert.NotEmpty(t, root)

	_, err = credential.MerkleRoot(nil)
	assert.Error(t, err)
}
