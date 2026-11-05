package recording_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/stretchr/testify/require"
)

func TestFITSessionRetainsNativeMetricsAndAllRowOwnership(t *testing.T) {
	t.Parallel()
	value, err := fit.Decode(t.Context(), bytes.NewReader(syntheticFIT(t, 1)), source())
	require.NoError(t, err)
	require.Equal(t, []activity.Session{{
		Sport: "cycling", Subsport: "virtual_activity", NormalizedSport: activity.SportVirtualRide,
		Context:   activity.Context{Virtual: new(true)},
		StartedAt: value.Timing.NativeStartedAt, EndedAt: value.Summary.EndedAt,
		NativeTimestamp: value.Timing.NativeTimestamp,
		SampleCount:     1, LapCount: 1, EventCount: 1, Metrics: value.Summary.Metrics,
	}}, value.Sessions)
}

func TestFITSessionPreservesWriteTimeBesideDeclaredEnd(t *testing.T) {
	t.Parallel()

	native := timingSession()
	native.Timestamp = native.StartTime
	native.MessageIndex = typedef.MessageIndex(0)
	native.FirstLapIndex, native.NumLaps = 0, 0
	value := decodeTimedFIT(t, native, native.StartTime, native.StartTime.Add(59*time.Second))
	require.Len(t, value.Sessions, 1)
	session := value.Sessions[0]
	require.Equal(t, new(native.Timestamp), session.NativeTimestamp)
	require.Equal(t, new(native.StartTime.Add(time.Minute)), value.Summary.EndedAt)
	require.Equal(t, []*int{new(0), new(0), new(0)},
		[]*int{session.NativeIndex, session.NativeFirstLap, session.NativeLapCount})
	require.Equal(t, new(60.0), session.Metrics.Elapsed)
}

func TestFITSessionDoesNotGainDerivedMetrics(t *testing.T) {
	t.Parallel()

	native := timingSession()
	value := decodeTimedFIT(t, native, native.StartTime, time.Time{})
	require.Len(t, value.Sessions, 1)
	require.Equal(t, 2, value.Sessions[0].SampleCount)
	require.Nil(t, value.Sessions[0].Metrics.Distance)
	require.Nil(t, value.Sessions[0].Metrics.AverageHeartRate)
	require.Equal(t, new(140.0), value.Summary.Metrics.AverageHeartRate)
	require.Nil(t, value.Sessions[0].NativeIndex)
	require.Nil(t, value.Sessions[0].NativeFirstLap)
	require.Nil(t, value.Sessions[0].NativeLapCount)
}
