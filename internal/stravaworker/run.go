package stravaworker

import (
	"context"
	"crypto/tls"
	"errors"
	"log/slog"

	"github.com/ericbutera/move/internal/core/observability"
	integration "github.com/ericbutera/move/internal/integrations/strava"
	"github.com/samber/lo"
	"go.opentelemetry.io/otel"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/contrib/opentelemetry"
	"go.temporal.io/sdk/interceptor"
	temporallog "go.temporal.io/sdk/log"
	"go.temporal.io/sdk/worker"
)

func Run(ctx context.Context, settings Config, logger *slog.Logger) (result error) {
	shutdown := observability.InitTracing(ctx, settings.ServiceName, settings.Version, settings.Environment)
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), settings.ShutdownTimeout)
		defer cancel()

		result = errors.Join(result, shutdown(shutdownCtx))
	}()

	tracing := lo.Must(opentelemetry.NewTracingInterceptor(opentelemetry.TracerOptions{
		Tracer: otel.Tracer(settings.ServiceName), TextMapPropagator: otel.GetTextMapPropagator(),
	}))

	options := client.Options{
		HostPort: settings.Address, Namespace: settings.Namespace,
		Logger: temporallog.NewStructuredLogger(logger), Interceptors: []interceptor.ClientInterceptor{tracing},
	}
	if settings.TemporalTLS || settings.TemporalAPIKey != "" {
		options.ConnectionOptions.TLS = &tls.Config{MinVersion: tls.VersionTLS12}
	}

	if settings.TemporalAPIKey != "" {
		options.Credentials = client.NewAPIKeyStaticCredentials(settings.TemporalAPIKey)
	}

	startupCtx, cancel := context.WithTimeout(ctx, settings.StartupTimeout)
	connection := lo.Must(client.DialContext(startupCtx, options))

	cancel()

	defer connection.Close()

	runner := worker.New(connection, settings.TaskQueue, worker.Options{
		LocalActivityWorkerOnly: true, WorkerStopTimeout: settings.ShutdownTimeout,
	})
	integration.Register(runner)

	lo.Must0(runner.Start())
	defer runner.Stop()

	logger.Info("Strava no-op worker started", "namespace", settings.Namespace, "task_queue", settings.TaskQueue)

	if !settings.Gateway.Enabled {
		<-ctx.Done()

		return nil
	}

	receiver := startGateway(ctx, settings, connection)
	defer func() { result = errors.Join(result, receiver.close()) }()

	logger.Info("Gateway deferred receiver started", "address", settings.Gateway.Address)

	return receiver.wait(ctx)
}
