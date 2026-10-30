package stravaworker

import (
	"context"
	"fmt"
	"net"
	"time"

	consumer "github.com/ericbutera/move/internal/integrations/stravagateway"
	"github.com/ericbutera/move/internal/storage/database"
	"github.com/ericbutera/move/internal/storage/gateway"
	"github.com/samber/lo"
	"go.temporal.io/sdk/client"
	"google.golang.org/grpc"
)

type gatewayRuntime struct {
	server   *grpc.Server
	database *database.Connection
	stopped  chan error
	timeout  time.Duration
}

func startGateway(ctx context.Context, settings Config, temporal client.Client) *gatewayRuntime {
	startupCtx, cancel := context.WithTimeout(ctx, settings.StartupTimeout)
	defer cancel()

	connection := database.Open(startupCtx, settings.DatabaseURL)
	repository := gateway.NewRepository(connection.Client)
	lo.Must0(repository.Ready(startupCtx))
	service := consumer.NewDeliveryService(repository, consumer.NewTemporalSubmitter(temporal, settings.TaskQueue),
		time.Now)
	handler := consumer.NewDeliveryHandler(service, settings.Gateway.AppID)
	server := consumer.NewServer(settings.Gateway, handler)
	listenerConfig := new(net.ListenConfig)
	listener := lo.Must(listenerConfig.Listen(startupCtx, "tcp", settings.Gateway.Address))

	runtime := &gatewayRuntime{
		server: server, database: connection, stopped: make(chan error, 1), timeout: settings.ShutdownTimeout,
	}
	go func() { runtime.stopped <- server.Serve(listener) }()

	return runtime
}

func (runtime *gatewayRuntime) wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return nil
	case err := <-runtime.stopped:
		return fmt.Errorf("serve gateway receiver: %w", err)
	}
}

func (runtime *gatewayRuntime) close() error {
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

	return runtime.database.Close()
}
