package recording_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func speedSamples() []activity.Sample {
	start := time.Unix(0, 0).UTC()

	return []activity.Sample{{Time: new(start), Distance: new(0.0)}, {Time: new(start.Add(10 * time.Second)), Distance: new(50.0)}}
}

func lastSpeedFrame(samples []activity.Sample) (last recording.ObservationFrame) {
	for frame := range recording.ObservationFrames(samples) {
		last = frame
	}

	return last
}

func TestProjectedSpeedFeedsSummaryAndDisplayWithoutChangingSources(t *testing.T) {
	t.Parallel()

	samples := speedSamples()
	decisions := recording.ProjectSamples(samples)
	value := activity.Recording{Samples: samples}
	require.NoError(t, recording.SummarizeProjected(&value, decisions))
	points, err := recording.DisplayPoints(value, decisions)
	require.NoError(t, err)
	require.Equal(t, new(5.0), value.Summary.Metrics.MaxSpeed)
	require.Equal(t, "interval-max-plausible-speed", value.Summary.Metrics.Provenance["max_speed"])
	require.Equal(t, new(5.0), points[1].SpeedMPS)
	require.Nil(t, samples[1].Speed)
}

func TestProjectedSpeedPreservesNativeZeroAndMaximum(t *testing.T) {
	t.Parallel()

	samples := speedSamples()
	samples[1].Speed = new(0.0)
	decisions := recording.ProjectSamples(samples)
	require.Equal(t, new(0.0), lastSpeedFrame(samples).SpeedMPS(samples, decisions))
	value := activity.Recording{Samples: samples, Summary: activity.Summary{Metrics: activity.Metrics{MaxSpeed: new(20.0)}}}
	require.NoError(t, recording.SummarizeProjected(&value, decisions))
	require.Equal(t, new(20.0), value.Summary.Metrics.MaxSpeed)
}

func TestProjectedSpeedRejectsUnsupportedIntervals(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name              string
		seconds, distance float64
		source            string
		continuous        bool
	}{
		{"clock reversal", -1, 50, "counter", true},
		{"same timestamp", 0, 50, "counter", true},
		{"long gap", recording.MaxProgressInterval, 50, "counter", true},
		{"unsupported speed", 1, recording.MaxSupportedSpeed + 1, "counter", true},
		{"estimated distance", 10, 50, "speed-estimate", true},
		{"broken interval", 10, 50, "counter", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			samples := speedSamples()
			samples[1].Time = new(samples[0].Time.Add(time.Duration(test.seconds * float64(time.Second))))
			decisions := []recording.SampleDecision{{}, {DistancePrevious: new(0), DistanceDelta: new(test.distance), DistanceSource: test.source}}
			decisions[1].MetricsContinuous = test.continuous
			require.Nil(t, lastSpeedFrame(samples).SpeedMPS(samples, decisions))
		})
	}
}
