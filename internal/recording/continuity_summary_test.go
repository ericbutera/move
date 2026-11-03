package recording_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func gpsSample(longitude, seconds, distance, elevation float64) activity.Sample {
	start := time.Date(2026, time.November, 1, 13, 0, 0, 0, time.UTC)

	return activity.Sample{
		Time:     new(start.Add(time.Duration(seconds * float64(time.Second)))),
		Latitude: new(0.0), Longitude: new(longitude),
		Distance: new(distance), Elevation: new(elevation),
	}
}

func TestGPSContinuityRejectsSpikeEdgesWithoutChangingObservationsOrNativeTotals(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.ContinuityVersion = 1

	value.Samples = []activity.Sample{
		gpsSample(0, 0, 0, 100), gpsSample(0.0001, 10, 10, 110),
		gpsSample(0.004, 11, 400, 500), gpsSample(0.00011, 12, 410, 112),
		gpsSample(0.0002, 22, 420, 115),
	}

	original := append([]activity.Sample(nil), value.Samples...)
	recording.Summarize(&value)
	require.Equal(t, new(20.0), value.Summary.Metrics.Distance)
	require.Equal(t, new(13.0), value.Summary.Metrics.Ascent)
	require.Equal(t, "continuous-samples-v1", value.Summary.Metrics.Provenance["distance"])
	require.Equal(t, original, value.Samples)

	var policy recording.Continuity

	decisions := make([]recording.ContinuityStep, 0, len(value.Samples))

	for index := range value.Samples {
		decisions = append(decisions, policy.Next(&value.Samples[index]))
	}

	require.False(t, decisions[2].GPSAccepted)
	require.False(t, decisions[3].GPSConnected)
	require.True(t, decisions[4].GPSConnected)
	require.NotEqual(t, decisions[1].PartNo, decisions[3].PartNo)

	value.Summary.Metrics = activity.Metrics{
		Distance: new(999.0), Ascent: new(888.0), Provenance: map[string]string{
			"distance": "recorded-session", "ascent": "recorded-session",
		},
	}
	recording.Summarize(&value)
	require.Equal(t, new(999.0), value.Summary.Metrics.Distance)
	require.Equal(t, new(888.0), value.Summary.Metrics.Ascent)
	require.Equal(t, "recorded-session", value.Summary.Metrics.Provenance["distance"])
}

func TestGPSContinuitySplitsTwoMinuteGapWithoutInventingDistance(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.ContinuityVersion = 1

	value.Samples = []activity.Sample{
		gpsSample(0, 0, 0, 100), gpsSample(0.0001, 10, 10, 110),
		gpsSample(0.003, 130, 300, 200), gpsSample(0.0031, 140, 310, 205),
	}
	recording.Summarize(&value)
	require.Equal(t, new(20.0), value.Summary.Metrics.Distance)
	require.Equal(t, new(15.0), value.Summary.Metrics.Ascent)

	var policy recording.Continuity
	policy.Next(&value.Samples[0])

	before := policy.Next(&value.Samples[1])

	after := policy.Next(&value.Samples[2])
	require.Equal(t, "time-gap", after.Reason)
	require.True(t, after.GPSAccepted)
	require.NotEqual(t, before.PartNo, after.PartNo)
}

func TestUntimedGeometryAndSensorOnlyDistanceRemainSupported(t *testing.T) {
	t.Parallel()

	var policy recording.Continuity

	first, second := gpsSample(0, 0, 0, 100), gpsSample(0.001, 0, 100, 110)

	first.Time, second.Time = nil, nil
	policy.Next(&first)
	require.True(t, policy.Next(&second).GPSConnected, "missing time must not imply zero travel time")

	value := recording.New(source())
	value.ContinuityVersion = 1

	value.Samples = []activity.Sample{{Distance: new(0.0)}, {Distance: new(100.0)}}
	recording.Summarize(&value)
	require.Equal(t, new(100.0), value.Summary.Metrics.Distance)
	require.Nil(t, value.Summary.Metrics.Elapsed)
}

func TestContinuityBreaksReversedTimeAndAntimeridianWithoutReordering(t *testing.T) {
	t.Parallel()

	var policy recording.Continuity

	first, second := gpsSample(0, 10, 0, 100), gpsSample(0.0001, 0, 10, 110)
	policy.Next(&first)

	step := policy.Next(&second)
	require.Equal(t, "time-reversal", step.Reason)
	require.False(t, step.MetricsContinuous)
	require.True(t, step.GPSAccepted)

	policy = recording.Continuity{}

	first, second = gpsSample(179.999, 0, 0, 100), gpsSample(-179.999, 60, 100, 110)
	policy.Next(&first)
	require.Equal(t, "antimeridian", policy.Next(&second).Reason)
}

func TestLegacyContinuityKeepsItsExistingFallbackPolicy(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.ContinuityVersion = 1

	value.ContinuityVersion = 0

	value.Samples = []activity.Sample{
		gpsSample(0, 0, 0, 100), gpsSample(0.004, 1, 400, 500),
	}
	recording.Summarize(&value)
	require.Equal(t, new(400.0), value.Summary.Metrics.Distance)
	require.Equal(t, new(400.0), value.Summary.Metrics.Ascent)
	require.Equal(t, "ordered-samples-v1", value.Summary.Metrics.Provenance["distance"])
}
