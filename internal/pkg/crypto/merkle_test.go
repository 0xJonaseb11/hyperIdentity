package crypto_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/crypto"
)

func TestMerkleProof(t *testing.T) {
	hashes := []string{"a", "b", "c", "d"}
	root, err := crypto.MerkleRoot(hashes)
	require.NoError(t, err)

	leaf, path, proofRoot, err := crypto.MerkleProof(hashes, 2)
	require.NoError(t, err)
	assert.Equal(t, "c", leaf)
	assert.Equal(t, root, proofRoot)
	assert.NotEmpty(t, path)
}

func TestMerkleProofInvalidIndex(t *testing.T) {
	_, _, _, err := crypto.MerkleProof([]string{"a"}, 1)
	assert.Error(t, err)
}
