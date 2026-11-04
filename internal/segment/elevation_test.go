package segment_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestEffortElevationUsesFullWindowAndClearsUnavailableMetrics(t *testing.T) {
	t.Parallel()

	samples := effortSamples(4)
	for index, height := range []float64{0, 10, 5, 15} {
		samples[index].Elevation = new(height)
	}

	efforts := []segment.Effort{{FirstSample: 0, LastSample: 3, DistanceMeters: 200}}
	require.NoError(t, segment.MeasureElevation(samples, recording.ProjectSamples(samples), efforts))
	require.Equal(t, new(20.0), efforts[0].AscentM)
	require.Equal(t, new(7.5), efforts[0].AverageGradePercent)

	samples[1].Elevation = nil
	require.NoError(t, segment.MeasureElevation(samples, recording.ProjectSamples(samples), efforts))
	require.Nil(t, efforts[0].AscentM)
	require.Nil(t, efforts[0].AverageGradePercent)
	require.ErrorIs(t, segment.MeasureElevation(samples, nil, efforts), activity.ErrIncompleteRecording)
}
