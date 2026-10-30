package stravagateway

import (
	"crypto/tls"

	gatewayv1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/samber/lo"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func NewServer(settings Config, handler *DeliveryHandler) *grpc.Server {
	lo.Must0(settings.Validate())
	tlsSettings := lo.Must(loadTLS(settings))
	tlsSettings.GetConfigForClient = func(*tls.ClientHelloInfo) (*tls.Config, error) { return loadTLS(settings) }
	server := grpc.NewServer(
		grpc.Creds(credentials.NewTLS(tlsSettings)),
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.UnaryInterceptor(settings.middleware),
		grpc.MaxRecvMsgSize(MaxPayloadBytes+1024),
	)
	gatewayv1.RegisterActivityDeliveryServiceServer(server, handler)

	ready := health.NewServer()
	ready.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	ready.SetServingStatus(gatewayv1.ActivityDeliveryService_ServiceDesc.ServiceName, healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(server, ready)

	return server
}
