package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func TestBikeGPSPolicyBoundaries(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		meters  float64
		seconds *float64
		reason  string
	}{
		{name: "exact speed allowed", meters: 45, seconds: new(1.0)},
		{name: "higher speed rejected", meters: 45.001, seconds: new(1.0), reason: "speed"},
		{name: "duplicate time uses one second", meters: 46, seconds: new(0.0), reason: "speed"},
		{name: "long gap still splits exact distance", meters: 5000, seconds: new(10000.0), reason: "time-gap"},
		{name: "long displacement without time", meters: 5000.001, reason: "distance"},
		{name: "untimed exact distance allowed", meters: 5000},
		{name: "before two minutes connected", meters: 201, seconds: new(119.999)},
		{name: "exact two minute gap split", meters: 201, seconds: new(120.0), reason: "time-gap"},
		{name: "exact gap displacement allowed", meters: 200, seconds: new(120.0)},
		{name: "untimed points have no inferred speed", meters: 100},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, test.reason, recording.GPSBreak(test.meters, test.seconds))
		})
	}
}

func TestContinuityKeepsSensorOnlyDistanceAndSplitsSourceBreaks(t *testing.T) {
	t.Parallel()

	var policy recording.Continuity
	require.False(t, policy.Next(&activity.Sample{Distance: new(0.0)}).MetricsContinuous)

	step := policy.Next(&activity.Sample{Distance: new(10.0)})
	require.False(t, step.GPSAccepted)
	require.True(t, step.MetricsContinuous)
	require.Equal(t, "missing-gps", step.Reason)

	step = policy.Next(&activity.Sample{Break: true, Distance: new(20.0)})
	require.False(t, step.MetricsContinuous)
	require.Equal(t, "source-break", step.Reason)
}
