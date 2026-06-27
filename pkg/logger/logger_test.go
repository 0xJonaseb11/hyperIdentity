package logger_test

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/0xJonaseb11/hyperIdentity/pkg/logger"
)

func TestLoggerWithFieldsAndLevels(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(log.Writer()) })

	l := logger.New().With(context.Background(), "identity_id", "abc")
	l.Info(context.Background(), "started")
	l.Debug(context.Background(), "debugging")
	l.Error(context.Background(), "failed", assert.AnError)

	out := buf.String()
	require.True(t, strings.Contains(out, "started"))
	require.True(t, strings.Contains(out, "identity_id"))
	require.True(t, strings.Contains(out, "failed"))
}
