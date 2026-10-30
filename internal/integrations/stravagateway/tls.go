package stravagateway

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"os"
)

var errCA = errors.New("gateway client CA is invalid")

func loadTLS(settings Config) (*tls.Config, error) {
	certificate, err := tls.LoadX509KeyPair(settings.CertFile, settings.KeyFile)
	if err != nil {
		return nil, err
	}

	pem, err := os.ReadFile(settings.CAFile)
	if err != nil {
		return nil, err
	}

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return nil, errCA
	}

	return &tls.Config{
		MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{certificate},
		ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: roots,
	}, nil
}
