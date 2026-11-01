package activities

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"time"

	"github.com/ericbutera/move/internal/integrations/strava"
	stravav1 "github.com/ericbutera/move/sdk/strava/gateway/v1"
	"github.com/samber/lo"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

func newServer(settings strava.ActivityConfig, handler *Handler) *grpc.Server {
	lo.Must0(settings.Validate())
	tlsSettings := lo.Must(strava.LoadTLS(settings))
	tlsSettings.GetConfigForClient = func(*tls.ClientHelloInfo) (*tls.Config, error) { return strava.LoadTLS(settings) }
	server := grpc.NewServer(
		grpc.Creds(credentials.NewTLS(tlsSettings)),
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.UnaryInterceptor(middleware(settings)),
		grpc.MaxRecvMsgSize(MaxPayloadBytes+1024),
	)
	stravav1.RegisterActivityDeliveryServiceServer(server, handler)

	ready := health.NewServer()
	ready.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	ready.SetServingStatus(stravav1.ActivityDeliveryService_ServiceDesc.ServiceName, healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(server, ready)

	return server
}

type Server struct {
	server  *grpc.Server
	stopped chan error
	timeout time.Duration
}

// Listen starts the authenticated Strava activity delivery endpoint.
func Listen(ctx context.Context, settings strava.ActivityConfig, service Acceptor, timeout time.Duration) *Server {
	startup, cancel := context.WithTimeout(ctx, settings.Timeout)
	defer cancel()

	server := newServer(settings, NewHandler(service, settings.AppID))
	listenerConfig := new(net.ListenConfig)
	listener := lo.Must(listenerConfig.Listen(startup, "tcp", settings.Address))

	runtime := &Server{server: server, stopped: make(chan error, 1), timeout: timeout}
	go func() { runtime.stopped <- server.Serve(listener) }()

	return runtime
}

func (runtime *Server) Wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return nil
	case err := <-runtime.stopped:
		return fmt.Errorf("serve Strava activity delivery: %w", err)
	}
}

func (runtime *Server) Close() {
	stopped := make(chan struct{})

	go func() {
		runtime.server.GracefulStop()
		close(stopped)
	}()

	timer := time.NewTimer(runtime.timeout)
	defer timer.Stop()

	select {
	case <-stopped:
	case <-timer.C:
		runtime.server.Stop()
	}
}
