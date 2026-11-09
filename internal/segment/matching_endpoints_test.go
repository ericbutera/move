package segment_test

import (
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestMatchingUsesTheWholeCurveCorridorAtEndpoints(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		start, end     float64
		short, matched bool
	}{
		"start inside corridor":                 {start: 45, matched: true},
		"end inside corridor":                   {end: 45, matched: true},
		"both inside corridor":                  {start: 45, end: 45, matched: true},
		"start outside corridor":                {start: 51},
		"end outside corridor":                  {end: 51},
		"short segment retains scaled corridor": {start: 20, short: true},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			definition, route := curvedTraversal()
			if test.short {
				definition.Points = definition.Points[:2]
				definition.DistanceMeters = curveDistance(definition.Points)
				route = route[:2]
			}

			const metresPerLongitudeDegree = 78626.79526771336

			route[0].Longitude -= test.start / metresPerLongitudeDegree
			route[len(route)-1].Longitude += test.end / metresPerLongitudeDegree

			efforts := segment.Match(definition, route)
			if !test.matched {
				require.Empty(t, efforts)

				return
			}

			require.Len(t, efforts, 1)
			require.Equal(t, route[0].Sample, efforts[0].FirstSample)
			require.Equal(t, route[len(route)-1].Sample, efforts[0].LastSample)
			require.InDelta(t, 60, *efforts[0].DurationSeconds, 1e-9)
		})
	}
}
