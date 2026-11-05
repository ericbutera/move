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
	require.Equal(t, activity.NewRouteDisplay(1, len(samples)), route.Route)
	_, err = recording.WindowRoute(samples, nil, [2]int{0, 1})
	require.ErrorIs(t, err, activity.ErrIncompleteRecording)
}

func TestWindowRouteCountsTheWholeSourceAfterDisplayLimits(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name                              string
		length, breakEvery, parts, points int
		reason                            string
	}{
		{"point limit", activity.MaxRouteDisplayPoints + 20, 0, 1, activity.MaxRouteDisplayPoints + 20, "point_limit"},
		{
			"part limit", 2 * (activity.MaxRouteDisplayParts + 9), 2, activity.MaxRouteDisplayParts + 9,
			2 * (activity.MaxRouteDisplayParts + 9), "part_limit",
		},
		{"discard singleton", 5, 2, 2, 4, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			samples := make([]activity.Sample, test.length)
			for index := range samples {
				samples[index] = progressPoint(float64(index), float64(index)*5)
				samples[index].Break = test.breakEvery > 0 && index%test.breakEvery == 0
			}

			result, err := recording.WindowRoute(samples, recording.ProjectSamples(samples), [2]int{0, len(samples) - 1})
			require.NoError(t, err)
			require.Equal(t, [2]int{test.parts, test.points}, [2]int{result.SourcePartCount, result.SourcePointCount})
			require.Equal(t, test.reason, result.UnavailableReason)

			if test.reason != "" {
				require.Empty(t, result.Parts)
			}
		})
	}
}

func TestWindowRoutePreservesSeparateAttempts(t *testing.T) {
	t.Parallel()

	samples := []activity.Sample{progressPoint(0, 0), progressPoint(1, 5), progressPoint(2, 10), progressPoint(3, 15)}
	decisions := recording.ProjectSamples(samples)
	result, err := recording.WindowRoute(samples, decisions, [2]int{0, 1}, [2]int{2, 3})
	require.NoError(t, err)
	require.Equal(t, 2, result.SourcePartCount)
	require.Equal(t, 4, result.SourcePointCount)
	require.Len(t, result.Parts, 2)

	empty, err := recording.WindowRoute(samples, decisions)
	require.NoError(t, err)
	require.Equal(t, activity.NewRouteDisplay(0, 0), empty.Route)
}
