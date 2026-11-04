package strava

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"os"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

var errCA = errors.New("strava-integration client CA is invalid")

// LoadTLS loads the shared mutual-TLS identity and trust roots.
func LoadTLS(settings SyncConfig) (*tls.Config, error) {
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

// NewConnection shares mutual-TLS transport between authorization and retained-file clients.
func NewConnection(settings ClientConfig) (*grpc.ClientConn, error) {
	if err := settings.Validate(); err != nil {
		return nil, err
	}

	tlsConfig, err := LoadTLS(SyncConfig{
		CertFile: settings.CertFile,
		KeyFile:  settings.KeyFile,
		CAFile:   settings.CAFile,
	})
	if err != nil {
		return nil, err
	}

	tlsConfig.RootCAs = tlsConfig.ClientCAs
	tlsConfig.ClientAuth = tls.NoClientCert
	tlsConfig.ServerName = settings.ServerName
	tlsConfig.VerifyConnection = func(state tls.ConnectionState) error {
		if len(state.PeerCertificates) == 0 || len(state.VerifiedChains) == 0 {
			return errCA
		}

		uris := state.PeerCertificates[0].URIs
		if len(uris) != 1 || uris[0].String() != settings.Principal {
			return errCA
		}

		return nil
	}

	return grpc.NewClient(settings.Address,
		grpc.WithTransportCredentials(credentials.NewTLS(tlsConfig)),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
	)
}
