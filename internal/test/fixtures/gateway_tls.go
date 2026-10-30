package fixtures

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
)

type GatewayTLS struct {
	Config consumer.Config
	Client *tls.Config
}

func GatewayCertificates(tb testing.TB, principal string) GatewayTLS {
	tb.Helper()

	key := lo.Must(ecdsa.GenerateKey(elliptic.P256(), rand.Reader))
	now := time.Now()
	authority := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "synthetic-test-ca"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der := lo.Must(x509.CreateCertificate(rand.Reader, authority, authority, &key.PublicKey, key))
	authority = lo.Must(x509.ParseCertificate(der))
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	serverPEM, serverKey := gatewayCertificate(authority, key, GatewayServerName,
		"spiffe://example.test/receiver", x509.ExtKeyUsageServerAuth)
	clientPEM, clientKey := gatewayCertificate(authority, key, "", principal, x509.ExtKeyUsageClientAuth)
	directory := tb.TempDir()
	settings := consumer.Config{
		Enabled: true, Address: ":3022", AppID: GatewayAppID, Principal: GatewayPrincipal,
		CertFile: filepath.Join(directory, "server.pem"), KeyFile: filepath.Join(directory, "key.pem"),
		CAFile: filepath.Join(directory, "ca.pem"), Timeout: 5 * time.Second,
	}
	require.NoError(tb, os.WriteFile(settings.CertFile, serverPEM, 0o600))
	require.NoError(tb, os.WriteFile(settings.KeyFile, serverKey, 0o600))
	require.NoError(tb, os.WriteFile(settings.CAFile, caPEM, 0o600))

	roots := x509.NewCertPool()
	require.True(tb, roots.AppendCertsFromPEM(caPEM))

	return GatewayTLS{Config: settings, Client: &tls.Config{
		MinVersion: tls.VersionTLS13, RootCAs: roots, ServerName: GatewayServerName,
		Certificates: []tls.Certificate{lo.Must(tls.X509KeyPair(clientPEM, clientKey))},
	}}
}

func gatewayCertificate(
	authority *x509.Certificate, key *ecdsa.PrivateKey, name, principal string, usage x509.ExtKeyUsage,
) ([]byte, []byte) {
	leafKey := lo.Must(ecdsa.GenerateKey(elliptic.P256(), rand.Reader))

	leaf := &x509.Certificate{
		SerialNumber: lo.Must(rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))),
		NotBefore:    authority.NotBefore, NotAfter: authority.NotAfter,
		URIs:     []*url.URL{lo.Must(url.Parse(principal))},
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage},
	}
	if name != "" {
		leaf.DNSNames = []string{name}
	}

	certificate := lo.Must(x509.CreateCertificate(rand.Reader, leaf, authority, &leafKey.PublicKey, key))
	private := lo.Must(x509.MarshalPKCS8PrivateKey(leafKey))

	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: private})
}
