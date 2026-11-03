package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func TestSignalSummariesPreserveNativeValuesAndMissingSensors(t *testing.T) {
	t.Parallel()

	value := activity.Recording{Summary: activity.Summary{Metrics: activity.Metrics{
		Distance: new(600.0), Elapsed: new(60.0), Timer: new(40.0), Moving: new(20.0),
	}}, Samples: []activity.Sample{
		{HeartRate: new(100.0), Cadence: new(0.0), Power: new(0.0), Speed: new(5.0)},
		{HeartRate: new(140.0), Cadence: new(90.0), Power: new(200.0), Speed: new(15.0)},
		{},
	}}
	recording.SummarizeSignals(&value)
	metrics := value.Summary.Metrics
	require.InDelta(t, 10.0, *metrics.AverageSpeed, 1e-9)
	require.InDelta(t, 15.0, *metrics.MaxSpeed, 1e-9)
	require.InDelta(t, 120.0, *metrics.AverageHeartRate, 1e-9)
	require.InDelta(t, 140.0, *metrics.MaxHeartRate, 1e-9)
	require.InDelta(t, 45.0, *metrics.AverageCadence, 1e-9)
	require.InDelta(t, 90.0, *metrics.MaxCadence, 1e-9)
	require.InDelta(t, 100.0, *metrics.AveragePower, 1e-9)
	require.InDelta(t, 200.0, *metrics.MaxPower, 1e-9)
	require.Equal(t, "distance-elapsed-v1", metrics.Provenance["average_speed"])
	require.Equal(t, "sample-mean-v1", metrics.Provenance["average_heart_rate"])

	value.Summary.Metrics.AverageHeartRate = new(125.0)
	value.Summary.Metrics.Provenance["average_heart_rate"] = "recorded-session"
	recording.SummarizeSignals(&value)
	require.InDelta(t, 125.0, *value.Summary.Metrics.AverageHeartRate, 1e-9)
	require.Equal(t, "recorded-session", value.Summary.Metrics.Provenance["average_heart_rate"])
}

func TestMissingSignalsStayNullAndZeroIsRecorded(t *testing.T) {
	t.Parallel()

	value := activity.Recording{}
	recording.SummarizeSignals(&value)
	require.Nil(t, value.Summary.Metrics.AverageHeartRate)
	require.Nil(t, value.Summary.Metrics.MaxSpeed)
	value.Samples = []activity.Sample{{Power: new(0.0)}}
	recording.SummarizeSignals(&value)
	require.InDelta(t, 0.0, *value.Summary.Metrics.AveragePower, 1e-9)
	require.Nil(t, value.Summary.Metrics.AverageSpeed)
}
