// Package config parses the shared process configuration.
package config

import (
	"errors"
	"net/url"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/internal/integrations/strava/account"
	"github.com/samber/lo"
)

var ErrStravaIntegration = errors.New("strava integration requires an account client and receiver for the same app")

var ErrMapRenderer = errors.New("map renderer address and token must be configured together")

var ErrTemporalUIURL = errors.New("TEMPORAL_UI_URL must be an absolute HTTP or HTTPS URL without credentials, query or fragment")

var ErrInvalidTimeout = errors.New("process timeouts must be positive")

type Config struct {
	TemporalUIURL                    string `env:"TEMPORAL_UI_URL"`
	TemporalWorkflowSearchAttributes bool   `env:"TEMPORAL_WORKFLOW_SEARCH_ATTRIBUTES" envDefault:"false"`
	MapRendererAddress               string `env:"MAP_RENDERER_GRPC_ADDRESS"`
	MapServiceToken                  string `env:"MAP_SERVICE_TOKEN"`
	StravaEnabled                    bool   `env:"STRAVA_INTEGRATION_ENABLED"          envDefault:"false"`
	StravaAuthorization              account.Config
	StravaSync                       strava.SyncConfig
	ArchiveDirectory                 string        `env:"ARCHIVE_DIRECTORY"              envDefault:"/var/lib/move/archive-workspaces"`
	ArchiveWorker                    bool          `env:"ARCHIVE_WORKER"                 envDefault:"false"`
	UploadDirectory                  string        `env:"UPLOAD_DIRECTORY"`
	TemporalAddress                  string        `env:"TEMPORAL_ADDRESS"               envDefault:"localhost:7233"`
	TemporalNamespace                string        `env:"TEMPORAL_NAMESPACE"             envDefault:"move"`
	TemporalTLS                      bool          `env:"TEMPORAL_TLS"                   envDefault:"false"`
	TemporalAPIKey                   string        `env:"TEMPORAL_API_KEY"`
	OIDCAudience                     string        `env:"OIDC_AUDIENCE"`
	OIDCRequiredScope                string        `env:"OIDC_REQUIRED_SCOPE"            envDefault:"move:api"`
	OIDCIssuerURL                    string        `env:"OIDC_ISSUER_URL"`
	ServiceName                      string        `env:"OTEL_SERVICE_NAME,notEmpty"     envDefault:"move-api"`
	WorkerMetricsAddr                string        `env:"WORKER_METRICS_ADDR,notEmpty"   envDefault:":9090"`
	DatabaseURL                      string        `env:"DATABASE_URL,required,notEmpty"`
	APIAddr                          string        `env:"API_ADDR"                       envDefault:":3020"`
	Environment                      string        `env:"APP_ENV"                        envDefault:"local"`
	Version                          string        `env:"APP_VERSION"                    envDefault:"development"`
	CORSAllowedOrigins               []string      `env:"CORS_ALLOWED_ORIGINS"           envDefault:"http://localhost:3021"`
	StartupTimeout                   time.Duration `env:"STARTUP_TIMEOUT"                envDefault:"30s"`
	ShutdownTimeout                  time.Duration `env:"SHUTDOWN_TIMEOUT"               envDefault:"10s"`
	RequestTimeout                   time.Duration `env:"REQUEST_TIMEOUT"                envDefault:"30s"`
}

func Load() Config {
	settings := lo.Must(env.ParseAs[Config]())
	lo.Must0(settings.Validate())

	return settings
}

func (settings Config) Validate() error {
	if err := validateTemporalURL(settings.TemporalUIURL); err != nil {
		return err
	}

	if (settings.MapRendererAddress == "") != (settings.MapServiceToken == "") {
		return ErrMapRenderer
	}

	if settings.StartupTimeout <= 0 || settings.ShutdownTimeout <= 0 || settings.RequestTimeout <= 0 {
		return ErrInvalidTimeout
	}

	if !settings.StravaEnabled {
		return nil
	}

	if !settings.StravaAuthorization.Enabled || !settings.StravaSync.Enabled {
		return ErrStravaIntegration
	}

	if settings.StravaAuthorization.Enabled != settings.StravaSync.Enabled ||
		(settings.StravaSync.Enabled &&
			settings.StravaSync.AppID != settings.StravaAuthorization.AppID) {
		return ErrStravaIntegration
	}

	return errors.Join(settings.StravaAuthorization.Validate(), settings.StravaSync.Validate())
}

func validateTemporalURL(value string) error {
	if value == "" {
		return nil
	}

	parsed, err := url.Parse(value)
	if err != nil {
		return ErrTemporalUIURL
	}

	if (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return ErrTemporalUIURL
	}

	return nil
}
