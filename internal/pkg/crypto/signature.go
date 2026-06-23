package crypto

import (
	"crypto/ed25519"
	"fmt"
)

func VerifyEd25519(publicKey, message, signature []byte) error {
	if len(publicKey) != ed25519.PublicKeySize {
		return fmt.Errorf("invalid public key length: %d", len(publicKey))
	}
	if len(signature) != ed25519.SignatureSize {
		return fmt.Errorf("invalid signature length: %d", len(signature))
	}
	if !ed25519.Verify(publicKey, message, signature) {
		return fmt.Errorf("invalid signature")
	}
	return nil
}
