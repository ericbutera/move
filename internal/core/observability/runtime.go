package observability

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/samber/lo"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	exporter "go.opentelemetry.io/otel/exporters/prometheus"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/trace"
)

// InitMetrics exports library instruments beside the existing process metrics.
func InitMetrics(component string) (*PrometheusRegistry, func(context.Context) error) {
	registry := NewPrometheusRegistry(component)
	reader := lo.Must(exporter.New(exporter.WithRegisterer(registry.registry), exporter.WithNamespace("move"),
		exporter.WithoutTargetInfo(), exporter.WithoutScopeInfo()))
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader), sdkmetric.WithView(
		sdkmetric.NewView(sdkmetric.Instrument{Kind: sdkmetric.InstrumentKindHistogram, Unit: "s"}, sdkmetric.Stream{
			Aggregation: sdkmetric.AggregationExplicitBucketHistogram{
				Boundaries: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120, 300, 900, 3600, 21600, 86400},
			},
		}),
	))
	otel.SetMeterProvider(provider)

	return registry, provider.Shutdown
}

// ServeMetrics runs only after a worker has started successfully. A bind failure
// fails the worker rather than silently leaving it without health and metrics.
func ServeMetrics(ctx context.Context, address string, registry *PrometheusRegistry) (resultErr error) {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", registry.Handler())

	for _, path := range []string{"GET /health", "GET /ready"} {
		mux.HandleFunc(path, func(response http.ResponseWriter, _ *http.Request) { response.WriteHeader(http.StatusOK) })
	}

	server := &http.Server{Addr: address, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	defer func() { resultErr = errors.Join(resultErr, server.Close()) }()

	stopped := make(chan error, 1)
	go func() { stopped <- server.ListenAndServe() }()

	select {
	case err := <-stopped:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()

		return server.Shutdown(shutdown)
	}
}

// StartIO records one bounded storage operation without filenames or payloads.
//
//nolint:spancheck // The returned completion function owns the span.
func StartIO(ctx context.Context, operation string) (context.Context, func(error)) {
	ctx, span := otel.Tracer("move/storage").Start(ctx, operation, trace.WithSpanKind(trace.SpanKindClient))

	return ctx, func(err error) {
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "storage operation failed")
		}

		span.End()
	}
}
