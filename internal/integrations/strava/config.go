package strava

import (
	"errors"
	"net"
	"net/url"
	"time"
)

var errSettings = errors.New("strava activity delivery requires app identity, mutual TLS and a positive timeout")

type ActivityConfig struct {
	Enabled   bool          `env:"STRAVA_ACTIVITIES_ENABLED"`
	Address   string        `env:"STRAVA_ACTIVITIES_ADDRESS"   envDefault:":3022"`
	AppID     string        `env:"STRAVA_APP_ID"`
	Principal string        `env:"STRAVA_ACTIVITIES_PRINCIPAL"`
	CertFile  string        `env:"STRAVA_ACTIVITIES_CERT_FILE"`
	KeyFile   string        `env:"STRAVA_ACTIVITIES_KEY_FILE"`
	CAFile    string        `env:"STRAVA_ACTIVITIES_CA_FILE"`
	Timeout   time.Duration `env:"STRAVA_ACTIVITIES_TIMEOUT"   envDefault:"5s"`
}

func (settings ActivityConfig) Validate() error {
	if !settings.Enabled {
		return nil
	}

	principal, err := url.Parse(settings.Principal)
	if err != nil || !principal.IsAbs() || settings.AppID == "" ||
		settings.CertFile == "" || settings.KeyFile == "" || settings.CAFile == "" || settings.Timeout <= 0 {
		return errSettings
	}

	_, _, err = net.SplitHostPort(settings.Address)

	return err
}

// ClientConfig configures the authenticated strava-integration connection used for retained-file reads.
type ClientConfig struct {
	Address    string        `env:"ADDRESS"`
	ServerName string        `env:"SERVER_NAME"`
	CertFile   string        `env:"CERT_FILE"`
	KeyFile    string        `env:"KEY_FILE"`
	CAFile     string        `env:"CA_FILE"`
	Timeout    time.Duration `env:"TIMEOUT"     envDefault:"15s"`
}

func (settings ClientConfig) Validate() error {
	if settings.Address == "" || settings.ServerName == "" ||
		settings.CertFile == "" || settings.KeyFile == "" || settings.CAFile == "" || settings.Timeout <= 0 {
		return errSettings
	}

	return nil
}
