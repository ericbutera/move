package heatmap_test

import (
	"math"
	"testing"

	"github.com/ericbutera/move/internal/heatmap"
	"github.com/stretchr/testify/require"
)

func TestOverviewCenterUsesTheShortDatelineSpan(t *testing.T) {
	t.Parallel()

	for _, example := range []struct {
		bounds              [4]float64
		longitude, latitude float64
	}{
		{[4]float64{-86, 45, -84, 45}, -85, 45},
		{[4]float64{-179, -20, 179, 20}, -180, 0},
	} {
		center, valid := heatmap.BoundsCenter(example.bounds)
		require.True(t, valid)
		require.InDeltaSlice(t, []float64{example.longitude, example.latitude}, []float64{center.Longitude, center.Latitude}, 1e-10)
	}

	center, valid := heatmap.BoundsCenter([4]float64{-1, 0, 1, 60})
	require.True(t, valid)
	require.InDelta(t, 35.264389682754654, center.Latitude, 1e-10)
}

func TestOverviewRejectsInvalidSavedBounds(t *testing.T) {
	t.Parallel()

	for _, bounds := range [][4]float64{{math.NaN(), 0, 1, 1}, {0, 0, math.Inf(1), 1}, {1, 0, 0, 1}, {0, 2, 1, 1}, {-181, 0, 1, 1}} {
		_, valid := heatmap.BoundsCenter(bounds)
		require.False(t, valid)
	}
}
