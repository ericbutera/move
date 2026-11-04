package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func TestWindowRouteKeepsSavedPartsAndSourceBounds(t *testing.T) {
	t.Parallel()

	samples := make([]activity.Sample, 0, 8)
	for index := range 8 {
		samples = append(samples, progressPoint(float64(index), float64(index)*5))
	}

	samples[4].Break = true
	route, err := recording.WindowRoute(samples, recording.ProjectSamples(samples), [2]int{1, 6})
	require.NoError(t, err)
	require.Equal(t, "ready", route.Status)
	require.Len(t, route.Parts, 2)
	require.Len(t, route.Parts[0].Points, 3)
	require.Len(t, route.Parts[1].Points, 3)
	require.InDelta(t, *samples[1].Longitude, route.Parts[0].Points[0].Longitude, 1e-12)
	require.InDelta(t, *samples[6].Longitude, route.Parts[1].Points[2].Longitude, 1e-12)
}

func TestWindowRouteBoundsPayloadWithoutTruncatingAClimb(t *testing.T) {
	t.Parallel()

	samples := make([]activity.Sample, activity.MaxRouteDisplayPoints+1)
	for index := range samples {
		samples[index] = progressPoint(float64(index), float64(index)*5)
	}

	route, err := recording.WindowRoute(samples, recording.ProjectSamples(samples), [2]int{0, len(samples) - 1})
	require.NoError(t, err)
	require.Equal(t, activity.NewRouteDisplay(1, len(samples)), route)
	_, err = recording.WindowRoute(samples, nil, [2]int{0, 1})
	require.ErrorIs(t, err, activity.ErrIncompleteRecording)
}
