package segment_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestMatchingUsesSavedGPSEdgesIndependentlyOfDistanceEstimation(t *testing.T) {
	t.Parallel()

	definition, route := curvedTraversal()
	samples := make([]activity.Sample, len(route))

	decisions := make([]recording.SampleDecision, len(route))
	for index, point := range route {
		samples[index] = activity.Sample{Time: point.Time, Latitude: new(point.Latitude), Longitude: new(point.Longitude)}

		decisions[index] = recording.SampleDecision{
			GPSAccepted:       true,
			ProgressEstimated: true, ProgressStatus: "continuous",
		}
		if index > 0 {
			decisions[index].GPSPrevious = new(index - 1)
		}
	}
	// An estimate before this window must not poison every later effort in the part.
	decisions[0].ProgressStatus = "estimated"
	points, err := segment.Observations(samples, decisions)
	require.NoError(t, err)

	efforts := segment.Match(definition, points)
	require.Len(t, efforts, 1)
	require.Equal(t, 0, efforts[0].FirstSample)
	require.Equal(t, len(samples)-1, efforts[0].LastSample)

	decisions[3].ProgressStatus = "estimated"
	points, err = segment.Observations(samples, decisions)
	require.NoError(t, err)
	require.Len(t, segment.Match(definition, points), 1)

	decisions[3].ProgressStatus = "continuous"
	decisions[3].GPSPrevious = nil
	points, err = segment.Observations(samples, decisions)
	require.NoError(t, err)
	require.Empty(t, segment.Match(definition, points))

	_, err = segment.Observations(samples, nil)
	require.ErrorIs(t, err, activity.ErrIncompleteRecording)
}
