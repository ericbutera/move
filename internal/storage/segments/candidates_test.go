package segments_test

import (
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/stretchr/testify/require"
)

func TestCandidateBoundsConservativelyPadLatitudeAndLongitude(t *testing.T) {
	t.Parallel()

	for _, latitude := range []float64{0, 45, -75, 89.999} {
		points := []segment.Point{{Latitude: latitude, Longitude: 12}, {Latitude: latitude, Longitude: 12.1}}
		bounds := segments.CandidateEnvelope(points)
		require.LessOrEqual(t, bounds[1], latitude)
		require.GreaterOrEqual(t, bounds[3], latitude)
		require.LessOrEqual(t, bounds[0], 11.99)
		require.GreaterOrEqual(t, bounds[2], 12.11)
	}

	bounds := segments.CandidateEnvelope([]segment.Point{{Latitude: 40, Longitude: 179.999}, {Latitude: 40, Longitude: 180}})
	require.InDelta(t, -180, bounds[0], 1e-9)
	require.InDelta(t, 180, bounds[2], 1e-9)
}
