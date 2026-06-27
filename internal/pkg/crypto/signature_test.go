package crypto_test

import (
	"crypto/ed25519"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/crypto"
)

func TestVerifyEd25519(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)

	message := []byte("hyperidentity")
	signature := ed25519.Sign(priv, message)
	require.NoError(t, crypto.VerifyEd25519(pub, message, signature))

	assert.Error(t, crypto.VerifyEd25519(pub, []byte("tampered"), signature))
	assert.Error(t, crypto.VerifyEd25519([]byte("short"), message, signature))
	assert.Error(t, crypto.VerifyEd25519(pub, message, []byte("short")))
}
