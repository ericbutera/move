package account

import (
	"errors"
	"net/url"
	"time"
)

var ErrConfig = errors.New("strava authorization requires HTTPS, app identity, mutual TLS and a positive timeout")

type Config struct {
	Enabled    bool          `env:"STRAVA_AUTHORIZATION_ENABLED"     envDefault:"false"`
	Address    string        `env:"STRAVA_AUTHORIZATION_ADDRESS"`
	AppID      string        `env:"STRAVA_APP_ID"`
	CertFile   string        `env:"STRAVA_AUTHORIZATION_CERT_FILE"`
	KeyFile    string        `env:"STRAVA_AUTHORIZATION_KEY_FILE"`
	CAFile     string        `env:"STRAVA_AUTHORIZATION_CA_FILE"`
	Principal  string        `env:"STRAVA_AUTHORIZATION_PRINCIPAL"`
	ServerName string        `env:"STRAVA_AUTHORIZATION_SERVER_NAME"`
	PublicURL  string        `env:"STRAVA_AUTHORIZATION_PUBLIC_URL"`
	SiteURL    string        `env:"SITE_URL"`
	Timeout    time.Duration `env:"STRAVA_AUTHORIZATION_TIMEOUT"     envDefault:"15s"`
}

func (settings Config) Validate() error {
	if !settings.Enabled {
		return nil
	}

	if settings.Address == "" || settings.AppID == "" || settings.CertFile == "" ||
		settings.KeyFile == "" ||
		settings.CAFile == "" ||
		settings.Principal == "" ||
		settings.ServerName == "" ||
		settings.Timeout <= 0 {
		return ErrConfig
	}

	if !httpsOrigin(settings.SiteURL) || !httpsOrigin(settings.PublicURL) {
		return ErrConfig
	}

	return nil
}

func httpsOrigin(value string) bool {
	parsed, err := url.Parse(value)

	return err == nil && parsed.Scheme == "https" && parsed.Host != "" &&
		parsed.User == nil && parsed.Path == "" && parsed.RawQuery == "" && parsed.Fragment == ""
}
