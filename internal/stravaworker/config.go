// Package stravaworker wires the Strava Temporal worker process.
package stravaworker

import (
	"errors"
	"time"

	"github.com/caarlos0/env/v11"
	integration "github.com/ericbutera/move/internal/integrations/strava"
	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/samber/lo"
)

var (
	ErrInvalidSettings = errors.New("worker timeouts must be positive")
	errGatewayDatabase = errors.New("enabled gateway receiver requires DATABASE_URL")
)

type Config struct {
	Gateway         consumer.Config `envPrefix:"STRAVA_GATEWAY_"`
	DatabaseURL     string          `env:"DATABASE_URL"`
	ServiceName     string          `env:"OTEL_SERVICE_NAME"                  envDefault:"move-strava-worker"`
	Environment     string          `env:"APP_ENV"                            envDefault:"local"`
	Version         string          `env:"APP_VERSION"                        envDefault:"development"`
	Address         string          `env:"TEMPORAL_ADDRESS,required,notEmpty"`
	Namespace       string          `env:"TEMPORAL_NAMESPACE"                 envDefault:"move"`
	TaskQueue       string          `env:"TEMPORAL_TASK_QUEUE"`
	TemporalTLS     bool            `env:"TEMPORAL_TLS"`
	TemporalAPIKey  string          `env:"TEMPORAL_API_KEY"`
	StartupTimeout  time.Duration   `env:"STARTUP_TIMEOUT"                    envDefault:"30s"`
	ShutdownTimeout time.Duration   `env:"SHUTDOWN_TIMEOUT"                   envDefault:"10s"`
}

func Load() Config {
	settings := Config{TaskQueue: integration.DefaultTaskQueue}
	lo.Must0(env.Parse(&settings))
	lo.Must0(settings.Validate())

	return settings
}

func (settings Config) Validate() error {
	if settings.StartupTimeout <= 0 || settings.ShutdownTimeout <= 0 {
		return ErrInvalidSettings
	}

	if settings.Gateway.Enabled && settings.DatabaseURL == "" {
		return errGatewayDatabase
	}

	return settings.Gateway.Validate()
}
