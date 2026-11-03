package recording_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func TestDisplayViewsRetainPartialSensorsZeroAndClockGaps(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, time.November, 3, 12, 0, 0, 0, time.UTC)
	value := recording.New(source())
	value.Samples = []activity.Sample{
		{Time: new(start), Latitude: new(45.0), Longitude: new(-85.0)},
		{Time: new(start), HeartRate: new(120.0), Power: new(0.0)},
		{Time: new(start.Add(time.Second)), HeartRate: new(130.0)},
		{HeartRate: new(140.0)},
		{Time: new(start.Add(3 * time.Second)), HeartRate: new(150.0)},
		{Time: new(start.Add(2 * time.Second)), HeartRate: new(160.0)},
		{Time: new(start.Add(4 * time.Second)), HeartRate: new(170.0)},
	}
	points, err := recording.DisplayPoints(value, recording.ProjectSamples(value.Samples))
	require.NoError(t, err)
	require.Len(t, points, 4)
	require.Equal(t, 1, points[0].SampleNo)
	require.Equal(t, new(120.0), points[0].HeartRateBPM)
	require.Equal(t, new(0.0), points[0].PowerW)
	require.Nil(t, points[1].PowerW)
	require.True(t, points[2].Break)
	require.True(t, points[3].Break)
	require.InDelta(t, 4.0, points[3].ElapsedSeconds, 1e-9)
}

func TestDisplayReductionKeepsSourceBoundsAndHiddenBreaks(t *testing.T) {
	t.Parallel()

	value := recording.New(source())

	start := time.Date(2026, time.November, 3, 12, 0, 0, 0, time.UTC)
	for index := range 20001 {
		value.Samples = append(value.Samples, activity.Sample{
			Time:      new(start.Add(time.Duration(index) * time.Second)),
			HeartRate: new(100.0), Break: index == 7,
		})
	}

	points, err := recording.DisplayPoints(value, recording.ProjectSamples(value.Samples))
	require.NoError(t, err)
	require.LessOrEqual(t, len(points), recording.MaxChartPoints)
	require.Equal(t, 0, points[0].SampleNo)
	require.Equal(t, 20000, points[len(points)-1].SampleNo)
	require.True(t, points[1].Break, "a break between displayed observations must survive reduction")

	value.Samples = []activity.Sample{{HeartRate: new(100.0)}}
	points, err = recording.DisplayPoints(value, recording.ProjectSamples(value.Samples))
	require.NoError(t, err)
	require.Empty(t, points)

	_, err = recording.DisplayPoints(value, nil)
	require.ErrorIs(t, err, activity.ErrIncompleteRecording)
}
