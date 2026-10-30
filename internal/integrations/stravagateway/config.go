package stravagateway

import (
	"errors"
	"net"
	"net/url"
	"time"
)

var errSettings = errors.New("enabled gateway receiver requires app identity, mutual TLS files and positive timeout")

type Config struct {
	Enabled   bool          `env:"ENABLED"`
	Address   string        `env:"ADDRESS"   envDefault:":3022"`
	AppID     string        `env:"APP_ID"`
	Principal string        `env:"PRINCIPAL"`
	CertFile  string        `env:"CERT_FILE"`
	KeyFile   string        `env:"KEY_FILE"`
	CAFile    string        `env:"CA_FILE"`
	Timeout   time.Duration `env:"TIMEOUT"   envDefault:"5s"`
}

func (settings Config) Validate() error {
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
