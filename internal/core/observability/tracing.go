package observability

import (
	"context"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/samber/lo"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func InitTracing(ctx context.Context, serviceName, version, environment string) func(context.Context) error {
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))

	resource := resource.NewSchemaless(
		attribute.String("service.name", serviceName),
		attribute.String("service.version", version),
		attribute.String("deployment.environment.name", environment),
	)
	options := []sdktrace.TracerProviderOption{
		sdktrace.WithResource(resource),
		// Tail sampling must see successful and failed spans before making a decision.
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	}

	if exporterEnabled() {
		exporter := lo.Must(otlptracehttp.New(ctx))

		options = append(options, sdktrace.WithBatcher(exporter,
			sdktrace.WithBatchTimeout(2*time.Second),
			sdktrace.WithMaxExportBatchSize(256),
		))
	}

	provider := sdktrace.NewTracerProvider(options...)
	otel.SetTracerProvider(provider)

	return provider.Shutdown
}

func exporterEnabled() bool {
	if strings.EqualFold(os.Getenv("OTEL_SDK_DISABLED"), "true") ||
		strings.EqualFold(os.Getenv("OTEL_TRACES_EXPORTER"), "none") {
		return false
	}

	if exporter := strings.TrimSpace(os.Getenv("OTEL_TRACES_EXPORTER")); exporter != "" {
		for name := range strings.SplitSeq(exporter, ",") {
			if strings.EqualFold(strings.TrimSpace(name), "otlp") {
				return true
			}
		}

		return false
	}

	return strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT")) != "" ||
		strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")) != ""
}

// StartServerSpan returns the span to the caller, which ends it after handling the request.
//
//nolint:spancheck // span ownership transfers to the caller
func StartServerSpan(
	ctx context.Context,
	headers http.Header,
	name string,
	attrs ...attribute.KeyValue,
) (context.Context, trace.Span) {
	ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(headers))

	return otel.Tracer("move").Start(ctx, name,
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(attrs...),
	)
}

func TraceContextFromContext(ctx context.Context) TraceContext {
	carrier := propagation.MapCarrier{}
	otel.GetTextMapPropagator().Inject(ctx, carrier)

	return TraceContext{TraceParent: carrier.Get("traceparent"), TraceState: carrier.Get("tracestate")}
}

// StartJobSpan returns the span to the caller, which ends it after handling the job.
//
//nolint:spancheck // span ownership transfers to the caller
func StartJobSpan(
	ctx context.Context,
	traceparent string,
	tracestate string,
	name string,
	attrs ...attribute.KeyValue,
) (context.Context, trace.Span) {
	carrier := propagation.MapCarrier{}
	if traceparent != "" {
		carrier.Set("traceparent", traceparent)
	}

	if tracestate != "" {
		carrier.Set("tracestate", tracestate)
	}

	parent := otel.GetTextMapPropagator().Extract(context.Background(), carrier)
	parentSpanContext := trace.SpanContextFromContext(parent)

	options := []trace.SpanStartOption{trace.WithAttributes(attrs...)}

	options = append(options, trace.WithSpanKind(trace.SpanKindConsumer))
	if parentSpanContext.IsValid() {
		options = append(options, trace.WithLinks(trace.Link{SpanContext: parentSpanContext}))
	}

	return otel.Tracer("move").Start(ctx, name, options...)
}

func EndServerSpan(span trace.Span, statusCode int, err error) {
	if err != nil {
		span.RecordError(err)
	}

	if statusCode >= http.StatusInternalServerError || err != nil {
		span.SetStatus(codes.Error, http.StatusText(statusCode))
	}

	span.End()
}
