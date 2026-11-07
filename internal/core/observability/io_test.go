package observability_test

import (
	"context"
	"io"
	"testing"

	"github.com/ericbutera/move/internal/core/observability"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestStorageSpansPreserveParentAndFailure(t *testing.T) {
	t.Parallel()

	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	previous := otel.GetTracerProvider()

	otel.SetTracerProvider(provider)
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		require.NoError(t, provider.Shutdown(context.Background()))
	})

	ctx, parent := provider.Tracer("fixture").Start(context.Background(), "RunActivity:activity.create-samples")
	_, done := observability.StartIO(ctx, "storage.read-original")
	done(nil)

	_, failed := observability.StartIO(ctx, "storage.write-original")
	failed(io.ErrClosedPipe)
	parent.End()

	spans := exporter.GetSpans()
	require.Len(t, spans, 3)
	require.Equal(t, parent.SpanContext().SpanID(), spans[0].Parent.SpanID())
	require.Equal(t, "storage.read-original", spans[0].Name)
	require.Equal(t, codes.Unset, spans[0].Status.Code)
	require.Equal(t, codes.Error, spans[1].Status.Code)
	require.Empty(t, spans[0].Attributes)
}
