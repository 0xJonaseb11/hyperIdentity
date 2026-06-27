package validation_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/0xJonaseb11/hyperIdentity/internal/pkg/validation"
)

func TestIsDID(t *testing.T) {
	valid := "did:hyperidentity:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	assert.True(t, validation.IsDID(valid))
	assert.False(t, validation.IsDID("did:hyperidentity:short"))
	assert.False(t, validation.IsDID("did:example:123"))
	assert.False(t, validation.IsDID(""))
}

func TestIsCountryCode(t *testing.T) {
	assert.True(t, validation.IsCountryCode("US"))
	assert.True(t, validation.IsCountryCode("GB"))
	assert.False(t, validation.IsCountryCode("XX"))
	assert.False(t, validation.IsCountryCode(""))
}
