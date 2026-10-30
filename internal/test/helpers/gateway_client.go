package helpers

import (
	"context"
	"net"
	"testing"

	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/ericbutera/move/internal/test/fixtures"
	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/test/bufconn"
)

func GatewayDeliveryClient(
	tb testing.TB, handler *consumer.DeliveryHandler, principal string,
) gatewayv1.ActivityDeliveryServiceClient {
	tb.Helper()
	tls := fixtures.GatewayCertificates(tb, principal)
	listener := bufconn.Listen(1 << 20)
	server := consumer.NewServer(tls.Config, handler)

	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()

	tb.Cleanup(func() {
		server.Stop()
		require.NoError(tb, <-stopped)
		require.NoError(tb, listener.Close())
	})

	connection, err := grpc.NewClient("passthrough:///gateway-test",
		grpc.WithTransportCredentials(credentials.NewTLS(tls.Client)),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
	)
	require.NoError(tb, err)
	tb.Cleanup(func() { require.NoError(tb, connection.Close()) })

	return gatewayv1.NewActivityDeliveryServiceClient(connection)
}
