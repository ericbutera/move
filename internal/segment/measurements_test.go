package segment_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestEffortPeakIncludesCompleteBoundaryFramesWithoutBorrowingAdjacentSamples(t *testing.T) {
	t.Parallel()

	samples := alternatingEffortSamples(4)
	samples[0].HeartRate = new(220.0)
	samples[2].HeartRate, samples[4].HeartRate = new(150.0), new(180.0)
	samples[6].HeartRate = new(230.0)
	efforts := []segment.Effort{{FirstSample: 3, LastSample: 5}}
	require.NoError(t, segment.MeasureEfforts(samples, recording.ProjectSamples(samples), efforts))
	require.Equal(t, new(180.0), efforts[0].MaxHeartRateBPM)
	require.Nil(t, efforts[0].AscentM)
}

func TestEffortPeakRetainsZeroClearsMissingAndRejectsInvalidWindows(t *testing.T) {
	t.Parallel()

	samples := effortSamples(3)
	samples[1].HeartRate = new(0.0)
	efforts := []segment.Effort{{FirstSample: 0, LastSample: 2}}
	require.NoError(t, segment.MeasureEfforts(samples, recording.ProjectSamples(samples), efforts))
	require.Equal(t, new(0.0), efforts[0].MaxHeartRateBPM)

	samples[1].HeartRate = nil
	require.NoError(t, segment.MeasureEfforts(samples, recording.ProjectSamples(samples), efforts))
	require.Nil(t, efforts[0].MaxHeartRateBPM)
	require.ErrorIs(t, segment.MeasureEfforts(samples, nil, efforts), activity.ErrIncompleteRecording)
}
