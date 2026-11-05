package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func TestSessionZonesDoNotBridgeNativeLegs(t *testing.T) {
	t.Parallel()

	value := activity.Recording{Samples: zoneSamples(120, 120, 120, 181, 181, 181), Sessions: []activity.Session{{FirstSample: 0, SampleCount: 3}, {FirstSample: 3, SampleCount: 3}}}
	result, err := recording.AnalyzeHeartRateZones(value, []int{120, 140, 160, 180})
	require.NoError(t, err)
	assertZoneSeconds(t, result.Recording, [5]float64{30, 0, 0, 0, 20}, 0)
	assertZoneSeconds(t, result.Sessions[0], [5]float64{20, 0, 0, 0, 0}, 0)
	assertZoneSeconds(t, result.Sessions[1], [5]float64{0, 0, 0, 0, 20}, 0)
}

func TestSessionZonesRejectInvalidWindowsAndIgnoreConflictedBounds(t *testing.T) {
	t.Parallel()

	value := activity.Recording{Samples: zoneSamples(120, 120), Sessions: []activity.Session{{SampleCount: 3}, {}}}
	_, err := recording.AnalyzeHeartRateZones(value, []int{120, 140, 160, 180})
	require.ErrorIs(t, err, activity.ErrIncompleteRecording)

	value.Sessions[0].BoundsConflict = true
	result, err := recording.AnalyzeHeartRateZones(value, []int{120, 140, 160, 180})
	require.NoError(t, err)
	require.Empty(t, result.Sessions[0].Zones)
}
