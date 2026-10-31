// Package config parses the shared process configuration.
package config

import (
	"errors"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/ericbutera/move/internal/account"
	"github.com/samber/lo"
)

var (
	ErrInvalidTimeout  = errors.New("process timeouts must be positive")
	ErrUploadDirectory = errors.New("UPLOAD_DIRECTORY is required for imports")
	ErrBulkDirectory   = errors.New("BULK_DIRECTORY is required for bulk imports")
)

type Config struct {
	StravaAuthorization account.Config
	BulkEnabled         bool          `env:"BULK_ENABLED"                   envDefault:"false"`
	BulkDirectory       string        `env:"BULK_DIRECTORY"`
	BulkMetricsAddr     string        `env:"BULK_METRICS_ADDR"              envDefault:":3024"`
	ImportsEnabled      bool          `env:"IMPORTS_ENABLED"                envDefault:"false"`
	UploadDirectory     string        `env:"UPLOAD_DIRECTORY"`
	TemporalAddress     string        `env:"TEMPORAL_ADDRESS"               envDefault:"localhost:7233"`
	TemporalNamespace   string        `env:"TEMPORAL_NAMESPACE"             envDefault:"move"`
	TemporalTLS         bool          `env:"TEMPORAL_TLS"                   envDefault:"false"`
	TemporalAPIKey      string        `env:"TEMPORAL_API_KEY"`
	OIDCAudience        string        `env:"OIDC_AUDIENCE"`
	OIDCRequiredScope   string        `env:"OIDC_REQUIRED_SCOPE"            envDefault:"move:api"`
	OIDCIssuerURL       string        `env:"OIDC_ISSUER_URL"`
	ServiceName         string        `env:"OTEL_SERVICE_NAME,notEmpty"     envDefault:"move-api"`
	DatabaseURL         string        `env:"DATABASE_URL,required,notEmpty"`
	APIAddr             string        `env:"API_ADDR"                       envDefault:":3020"`
	Environment         string        `env:"APP_ENV"                        envDefault:"local"`
	Version             string        `env:"APP_VERSION"                    envDefault:"development"`
	CORSAllowedOrigins  []string      `env:"CORS_ALLOWED_ORIGINS"           envDefault:"http://localhost:3021"`
	StartupTimeout      time.Duration `env:"STARTUP_TIMEOUT"                envDefault:"30s"`
	ShutdownTimeout     time.Duration `env:"SHUTDOWN_TIMEOUT"               envDefault:"10s"`
	RequestTimeout      time.Duration `env:"REQUEST_TIMEOUT"                envDefault:"30s"`
}

func Load() Config {
	settings := lo.Must(env.ParseAs[Config]())
	lo.Must0(settings.Validate())

	return settings
}

func (settings Config) Validate() error {
	if (settings.ImportsEnabled || settings.BulkEnabled) && settings.UploadDirectory == "" {
		return ErrUploadDirectory
	}

	if settings.StartupTimeout <= 0 || settings.ShutdownTimeout <= 0 || settings.RequestTimeout <= 0 {
		return ErrInvalidTimeout
	}

	if settings.BulkEnabled && settings.BulkDirectory == "" {
		return ErrBulkDirectory
	}

	return settings.StravaAuthorization.Validate()
}
