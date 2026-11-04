package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/tcx"
	"github.com/stretchr/testify/require"
)

func TestTCXRetainsLapDeclarationsBeforeSharedSummaryRollup(t *testing.T) {
	t.Parallel()

	value, err := tcx.DecodeSamples(fixture(t, "laps.tcx"), source())
	require.NoError(t, err)
	require.Nil(t, value.Summary.Metrics.Timer)
	require.Len(t, value.Laps, 2)
	require.Equal(t, new(20.0), value.Laps[0].Metrics.Elapsed)
	require.Equal(t, new(10.0), value.Laps[0].Metrics.AverageSpeed)
	require.Equal(t, "lap-distance-timer", value.Laps[0].Metrics.Provenance["average_speed"])
	require.Equal(t, new(4.5), value.Laps[1].Metrics.AverageSpeed)
	require.Equal(t, "recorded-lap", value.Laps[1].Metrics.Provenance["average_speed"])

	require.NoError(t, recording.SummarizeProjected(&value, recording.ProjectSamples(value.Samples)))
	requireTCXRollup(t, value.Summary.Metrics)
}

func requireTCXRollup(t *testing.T, metrics activity.Metrics) {
	t.Helper()

	require.Equal(t, []*float64{new(250.0), new(70.0), new(40.0), nil, new(125520.0)},
		[]*float64{metrics.Distance, metrics.Elapsed, metrics.Timer, metrics.Moving, metrics.Energy})
	require.Equal(t, []*float64{new(5.875), new(150.0), new(95.0), new(175.0)},
		[]*float64{metrics.AverageSpeed, metrics.AverageHeartRate, metrics.AverageCadence, metrics.AveragePower})
	require.Equal(t, []*float64{new(15.0), new(180.0), new(110.0), new(300.0)},
		[]*float64{metrics.MaxSpeed, metrics.MaxHeartRate, metrics.MaxCadence, metrics.MaxPower})
	require.Equal(t, "lap-timer-weighted", metrics.Provenance["average_heart_rate"])
	require.Equal(t, "recorded-laps", metrics.Provenance["energy"])
}

func TestTCXRollupsRequireCompleteNativeCoverage(t *testing.T) {
	t.Parallel()

	value, err := tcx.DecodeSamples(fixture(t, "laps.tcx"), source())
	require.NoError(t, err)

	value.Laps[1].Metrics.Timer, value.Laps[1].Metrics.Energy, value.Laps[1].Metrics.MaxSpeed = nil, nil, nil
	value.Laps[1].Metrics.Distance = nil
	value.Samples = nil
	recording.Summarize(&value)
	require.Equal(t, []*float64{nil, nil, nil, nil, nil}, []*float64{
		value.Summary.Metrics.Timer, value.Summary.Metrics.Energy, value.Summary.Metrics.Distance,
		value.Summary.Metrics.AverageHeartRate, value.Summary.Metrics.MaxSpeed,
	})
}

func TestTCXTimerOnlyAndZeroReadingsStayDistinct(t *testing.T) {
	t.Parallel()

	value := decodeTCXLaps(t, `<Lap StartTime="2026-11-01T13:00:00Z"><TotalTimeSeconds>10</TotalTimeSeconds>
 <DistanceMeters>0</DistanceMeters><Calories>0</Calories><MaximumSpeed>0</MaximumSpeed>
 <AverageHeartRateBpm><Value>0</Value></AverageHeartRateBpm><Cadence>0</Cadence></Lap>`)
	require.Nil(t, value.Summary.Metrics.Elapsed)
	require.Nil(t, value.Laps[0].Metrics.Elapsed)
	require.Equal(t, new(10.0), value.Summary.Metrics.Timer)
	require.Equal(t, new(0.0), value.Summary.Metrics.Energy)
	require.Equal(t, new(0.0), value.Summary.Metrics.AverageSpeed)
	require.Equal(t, new(0.0), value.Summary.Metrics.AverageHeartRate)
	require.Equal(t, new(0.0), value.Summary.Metrics.AverageCadence)
}

func TestTCXZeroTimerDoesNotDivideOrWeightAnAverage(t *testing.T) {
	t.Parallel()

	value := decodeTCXLaps(t, "<Lap><TotalTimeSeconds>0</TotalTimeSeconds><DistanceMeters>10</DistanceMeters></Lap>")
	require.Equal(t, new(0.0), value.Summary.Metrics.Timer)
	require.Nil(t, value.Laps[0].Metrics.AverageSpeed)
	require.Nil(t, value.Summary.Metrics.AverageSpeed)
}

func TestTCXLapSpeedUsesElapsedOnlyWhenTimerIsAbsent(t *testing.T) {
	t.Parallel()

	value := decodeTCXLaps(t, `<Lap StartTime="2026-11-01T13:00:00Z"><DistanceMeters>300</DistanceMeters>
 <Track><Trackpoint><Time>2026-11-01T13:01:00Z</Time></Trackpoint></Track></Lap>`)
	require.Equal(t, new(5.0), value.Laps[0].Metrics.AverageSpeed)
	require.Equal(t, "lap-distance-elapsed", value.Laps[0].Metrics.Provenance["average_speed"])
	require.Nil(t, value.Laps[0].Metrics.Timer)
}

func TestTCXRunCadenceExtensionsRetainNativeValues(t *testing.T) {
	t.Parallel()

	value := decodeTCXLaps(t, `<Lap><TotalTimeSeconds>10</TotalTimeSeconds><Extensions>
 <LX xmlns="http://www.garmin.com/xmlschemas/ActivityExtension/v2">
 <AvgRunCadence>75</AvgRunCadence><MaxRunCadence>90</MaxRunCadence></LX></Extensions></Lap>`)
	require.Equal(t, new(75.0), value.Summary.Metrics.AverageCadence)
	require.Equal(t, new(90.0), value.Summary.Metrics.MaxCadence)
}

func TestTCXInvalidDeclarationsRemainMissing(t *testing.T) {
	t.Parallel()

	value := decodeTCXLaps(t, `<Lap><TotalTimeSeconds>-1</TotalTimeSeconds><DistanceMeters>NaN</DistanceMeters>
 <Calories>INF</Calories><MaximumSpeed>-1</MaximumSpeed></Lap>`)
	require.Equal(t, []*float64{nil, nil, nil, nil}, []*float64{
		value.Summary.Metrics.Timer, value.Summary.Metrics.Distance,
		value.Summary.Metrics.MaxSpeed, value.Summary.Metrics.Energy,
	})
}
