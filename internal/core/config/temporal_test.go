package config_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/stretchr/testify/require"
)

func TestTemporalUIURLValidation(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"", "https://temporal.example.test", "http://localhost:8080/ui"} {
		require.NoError(t, config.Config{TemporalUIURL: value, StartupTimeout: time.Second, ShutdownTimeout: time.Second, RequestTimeout: time.Second}.Validate())
	}

	for _, value := range []string{"javascript:alert(1)", "/relative", "https://user:secret@example.test", "https://example.test?q=1", "https://example.test#fragment"} {
		require.ErrorIs(t, config.Config{TemporalUIURL: value, StartupTimeout: time.Second, ShutdownTimeout: time.Second, RequestTimeout: time.Second}.Validate(), config.ErrTemporalUIURL)
	}
}
