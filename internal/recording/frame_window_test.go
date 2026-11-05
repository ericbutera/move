package recording_test

import (
	"slices"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func windowFrames(t *testing.T, samples []activity.Sample, bounds [2]int) []recording.ObservationFrame {
	t.Helper()

	frames, err := recording.WindowObservationFrames(samples, bounds)
	require.NoError(t, err)

	return slices.Collect(frames)
}

func TestObservationWindowKeepsBothEndpointSensorsAndOriginalIndexes(t *testing.T) {
	t.Parallel()

	first, last := progressPoint(1, 5), progressPoint(2, 10)
	samples := []activity.Sample{
		progressPoint(0, 0),
		{Time: first.Time, HeartRate: new(140.0)},
		first,
		last,
		{Time: last.Time, HeartRate: new(160.0)},
		progressPoint(3, 15),
	}
	original := slices.Clone(samples)
	frames := windowFrames(t, samples, [2]int{2, 3})
	require.Len(t, frames, 2)
	require.Equal(t, [4]int{1, 3, 3, 5}, [4]int{frames[0].FirstSample, frames[0].EndSample, frames[1].FirstSample, frames[1].EndSample})
	require.Equal(t, []*float64{new(140.0), new(160.0)}, []*float64{frames[0].Sample.HeartRate, frames[1].Sample.HeartRate})
	require.Equal(t, original, samples)
}

func TestObservationWindowCannotLookBackAcrossASameInstantBreak(t *testing.T) {
	t.Parallel()

	point := progressPoint(1, 5)
	samples := []activity.Sample{{Time: point.Time, HeartRate: new(200.0)}, {Time: point.Time, Break: true}, {Time: point.Time, HeartRate: new(120.0)}}
	frames := windowFrames(t, samples, [2]int{2, 2})
	require.Len(t, frames, 1)
	require.Equal(t, 1, frames[0].FirstSample)
	require.True(t, frames[0].Sample.Break)
	require.Equal(t, new(120.0), frames[0].Sample.HeartRate)
}

func TestObservationWindowKeepsUntimedRowsSeparateAndRejectsInvalidBounds(t *testing.T) {
	t.Parallel()

	samples := []activity.Sample{{}, {}, {}}
	frames := windowFrames(t, samples, [2]int{1, 1})
	require.Len(t, frames, 1)
	require.Equal(t, 1, frames[0].FirstSample)

	for _, bounds := range [][2]int{{-1, 1}, {2, 1}, {0, 3}} {
		_, err := recording.WindowObservationFrames(samples, bounds)
		require.ErrorIs(t, err, activity.ErrIncompleteRecording)
	}

	_, err := recording.WindowObservationFrames(nil, [2]int{0, 0})
	require.ErrorIs(t, err, activity.ErrIncompleteRecording)
}

func TestObservationWindowCanBeIteratedAgainAfterStoppingEarly(t *testing.T) {
	t.Parallel()

	samples := []activity.Sample{progressPoint(0, 0), progressPoint(1, 5), progressPoint(2, 10)}
	frames, err := recording.WindowObservationFrames(samples, [2]int{1, 2})
	require.NoError(t, err)

	for range frames {
		break
	}

	expected := windowFrames(t, samples, [2]int{1, 2})
	require.Equal(t, expected, slices.Collect(frames))
	require.Equal(t, expected, slices.Collect(frames))
}
