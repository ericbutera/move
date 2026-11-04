package strava

import (
	"errors"
	"net"
	"net/url"
	"time"
)

var errSettings = errors.New("enabled Strava sync server requires app identity, mutual TLS files and positive timeout")

type SyncConfig struct {
	Enabled   bool          `env:"STRAVA_SYNC_ENABLED"`
	Address   string        `env:"STRAVA_SYNC_ADDRESS"   envDefault:":3022"`
	AppID     string        `env:"STRAVA_APP_ID"`
	Principal string        `env:"STRAVA_SYNC_PRINCIPAL"`
	CertFile  string        `env:"STRAVA_SYNC_CERT_FILE"`
	KeyFile   string        `env:"STRAVA_SYNC_KEY_FILE"`
	CAFile    string        `env:"STRAVA_SYNC_CA_FILE"`
	Timeout   time.Duration `env:"STRAVA_SYNC_TIMEOUT"   envDefault:"5s"`
}

func (settings SyncConfig) Validate() error {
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
	Principal  string        `env:"PRINCIPAL"`
	ServerName string        `env:"SERVER_NAME"`
	CertFile   string        `env:"CERT_FILE"`
	KeyFile    string        `env:"KEY_FILE"`
	CAFile     string        `env:"CA_FILE"`
	Timeout    time.Duration `env:"TIMEOUT"     envDefault:"15s"`
}

func (settings ClientConfig) Validate() error {
	if settings.Address == "" || settings.ServerName == "" || settings.Principal == "" ||
		settings.CertFile == "" || settings.KeyFile == "" || settings.CAFile == "" || settings.Timeout <= 0 {
		return errSettings
	}

	return nil
}
