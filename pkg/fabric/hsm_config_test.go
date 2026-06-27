package fabric_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/pkg/fabric"
)

func TestHSMConfigValidateDisabled(t *testing.T) {
	cfg := fabric.HSMConfig{Enabled: false}
	require.NoError(t, cfg.Validate())
}

func TestHSMConfigValidateEnabledRequiresFields(t *testing.T) {
	cfg := fabric.HSMConfig{Enabled: true}
	require.Error(t, cfg.Validate())
}
