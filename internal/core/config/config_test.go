package config_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/ericbutera/move/internal/test/fixtures"
	"github.com/stretchr/testify/assert"
)

func loadConfig(tb testing.TB) config.Config {
	tb.Helper()
	tb.Setenv("DATABASE_URL", fixtures.DatabaseURL)

	return config.Load()
}

func TestLoadDefaults(t *testing.T) {
	settings := loadConfig(t)
	assert.Equal(t, fixtures.ServiceName, settings.ServiceName)
	assert.Equal(t, ":3020", settings.APIAddr)
	assert.Equal(t, 30*time.Second, settings.RequestTimeout)
}

func TestLoadServiceNameOverride(t *testing.T) {
	t.Setenv("OTEL_SERVICE_NAME", fixtures.ServiceOverride)
	settings := loadConfig(t)
	assert.Equal(t, fixtures.ServiceOverride, settings.ServiceName)
}
