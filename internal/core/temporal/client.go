// Package temporal configures the shared authenticated Temporal client.
package temporal

import (
	"context"
	"crypto/tls"
	"log/slog"

	"github.com/ericbutera/move/internal/core/config"
	"github.com/samber/lo"
	"go.opentelemetry.io/otel"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/contrib/opentelemetry"
	"go.temporal.io/sdk/interceptor"
	temporallog "go.temporal.io/sdk/log"
)

func Connect(ctx context.Context, settings config.Config, logger *slog.Logger) client.Client {
	tracing := lo.Must(opentelemetry.NewTracingInterceptor(opentelemetry.TracerOptions{
		Tracer: otel.Tracer(settings.ServiceName), TextMapPropagator: otel.GetTextMapPropagator(),
	}))

	options := client.Options{
		HostPort: settings.TemporalAddress, Namespace: settings.TemporalNamespace,
		Logger: temporallog.NewStructuredLogger(logger), Interceptors: []interceptor.ClientInterceptor{tracing},
		MetricsHandler: opentelemetry.NewMetricsHandler(opentelemetry.MetricsHandlerOptions{UseMonotonicCounters: true}),
	}
	if settings.TemporalTLS || settings.TemporalAPIKey != "" {
		options.ConnectionOptions.TLS = &tls.Config{MinVersion: tls.VersionTLS12}
	}

	if settings.TemporalAPIKey != "" {
		options.Credentials = client.NewAPIKeyStaticCredentials(settings.TemporalAPIKey)
	}

	startup, cancel := context.WithTimeout(ctx, settings.StartupTimeout)
	defer cancel()

	return lo.Must(client.DialContext(startup, options))
}
