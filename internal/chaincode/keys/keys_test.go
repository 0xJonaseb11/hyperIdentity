package keys_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/0xJonaseb11/hyperIdentity/internal/chaincode/keys"
)

func TestMakeKey(t *testing.T) {
	assert.Equal(t, "identity~status~ACTIVE", keys.MakeKey(keys.ObjectIdentity, "status", "ACTIVE"))
	assert.Equal(t, "migration~status~PENDING", keys.MakeKey(keys.ObjectMigration, "status", "PENDING"))
}
