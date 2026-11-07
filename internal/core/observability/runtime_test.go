package observability_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/core/observability"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.temporal.io/sdk/contrib/opentelemetry"
)

func TestNativeWorkflowMetrics(t *testing.T) {
	t.Parallel()

	previous := otel.GetMeterProvider()
	registry, stop := observability.InitMetrics("go_worker")

	t.Cleanup(func() {
		otel.SetMeterProvider(previous)
		require.NoError(t, stop(context.Background()))
	})

	handler := opentelemetry.NewMetricsHandler(opentelemetry.MetricsHandlerOptions{
		Meter: otel.Meter("temporal-sdk-go"), UseMonotonicCounters: true,
	}).WithTags(map[string]string{"workflow_type": "upload.manual", "activity_type": "activity.create-samples"})
	handler.Counter("temporal_workflow_completed").Inc(1)
	handler.Timer("temporal_activity_execution_latency").Record(3 * time.Second)

	families, err := registry.Gatherer().Gather()
	require.NoError(t, err)

	var foundCounter, foundHistogram bool

	for _, family := range families {
		switch family.GetName() {
		case "move_temporal_workflow_completed_total":
			foundCounter = true

			require.InDelta(t, 1.0, family.GetMetric()[0].GetCounter().GetValue(), 1e-9)
		case "move_temporal_activity_execution_latency_seconds":
			foundHistogram = true
			histogram := family.GetMetric()[0].GetHistogram()
			require.Equal(t, uint64(1), histogram.GetSampleCount())
			require.InDelta(t, 3.0, histogram.GetSampleSum(), 1e-9)
			require.InDelta(t, 86400.0, histogram.GetBucket()[len(histogram.GetBucket())-1].GetUpperBound(), 1e-9)
		}
	}

	require.True(t, foundCounter)
	require.True(t, foundHistogram)
}
