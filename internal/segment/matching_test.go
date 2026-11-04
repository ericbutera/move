package segment_test

import (
	"slices"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestMatchingRetainsRepeatedTraversalsAndSourceIndexes(t *testing.T) {
	t.Parallel()

	definition, route := curvedTraversal()

	second := slices.Clone(route)
	for index := range second {
		second[index].Sample += 100

		second[index].Part++
		if second[index].PreviousSample != nil {
			second[index].PreviousSample = new(*second[index].PreviousSample + 100)
		}

		second[index].Time = new(second[index].Time.Add(time.Hour))
	}

	efforts := segment.Match(definition, append(route, second...))
	require.Len(t, efforts, 2)
	require.Equal(t, 0, efforts[0].FirstSample)
	require.Equal(t, 60, efforts[0].LastSample)
	require.Equal(t, 100, efforts[1].FirstSample)
	require.Equal(t, route[0].Time, efforts[0].StartedAt)
	require.Equal(t, second[0].Time, efforts[1].StartedAt)
	require.InDelta(t, 60, *efforts[0].DurationSeconds, 0.001)
	require.InDelta(t, definition.DistanceMeters, efforts[0].DistanceMeters, 0.1)
}

func TestMatchingRejectsReverseShortcutIncompleteAndDiscontinuousRoutes(t *testing.T) {
	t.Parallel()

	definition, route := curvedTraversal()
	reversed := slices.Clone(route)
	slices.Reverse(reversed)

	for index := range reversed {
		reversed[index].Time = new(route[0].Time.Add(time.Duration(index) * time.Second))
		reversed[index].Sample = route[index].Sample
		reversed[index].PreviousSample = route[index].PreviousSample
	}

	broken := slices.Clone(route)
	for index := 3; index < len(broken); index++ {
		broken[index].Part++
	}

	shortcut := []segment.Observation{route[0], route[len(route)-1]}
	shortcut[1].PreviousSample = new(shortcut[0].Sample)
	estimated := slices.Clone(route)
	estimated[3].Estimated = true
	clockReversed := slices.Clone(route)
	clockReversed[3].Time = new(*route[0].Time)
	wrongCurve := slices.Clone(route)
	wrongCurve[1].Point = segment.Point{Latitude: 45, Longitude: -84.999}
	wrongCurve[3].Point = segment.Point{Latitude: 45.001, Longitude: -84.998}
	wrongCurve[5].Point = segment.Point{Latitude: 45.002, Longitude: -84.997}

	tests := map[string][]segment.Observation{
		"reverse": reversed, "partial": route[:len(route)-2], "broken": broken,
		"shortcut": shortcut, "different curve": wrongCurve,
		"estimated progress": estimated, "reversed time": clockReversed,
	}
	for name, points := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			require.Empty(t, segment.Match(definition, points))
		})
	}
}

func TestOverlappingDefinitionsMatchIndependentlyAndUntimedRoutesStayUntimed(t *testing.T) {
	t.Parallel()

	full, route := curvedTraversal()
	short := segment.Definition{Points: full.Points[2:5], DistanceMeters: curveDistance(full.Points[2:5])}
	require.Len(t, segment.Match(full, route), 1)
	overlap := segment.Match(short, route)
	require.Len(t, overlap, 1)
	require.Equal(t, 20, overlap[0].FirstSample)
	require.Equal(t, 40, overlap[0].LastSample)

	for index := range route {
		route[index].Time = nil
	}

	untimed := segment.Match(full, route)
	require.Len(t, untimed, 1)
	require.Nil(t, untimed[0].DurationSeconds)
	require.Nil(t, untimed[0].StartedAt)
}

func curvedTraversal() (segment.Definition, []segment.Observation) {
	points := []segment.Point{
		{Latitude: 45, Longitude: -85},
		{Latitude: 45.001, Longitude: -85},
		{Latitude: 45.001, Longitude: -84.999},
		{Latitude: 45.002, Longitude: -84.999},
		{Latitude: 45.002, Longitude: -84.998},
		{Latitude: 45.003, Longitude: -84.998},
		{Latitude: 45.003, Longitude: -84.997},
	}

	return segment.Definition{Points: points, DistanceMeters: curveDistance(points)}, observationsAlong(points)
}

func observationsAlong(points []segment.Point) []segment.Observation {
	start := time.Date(2026, time.November, 3, 12, 0, 0, 0, time.UTC)

	route := make([]segment.Observation, len(points))
	for index, point := range points {
		route[index] = segment.Observation{
			Point: point, Sample: index * 10,
			Time: new(start.Add(time.Duration(index*10) * time.Second)),
		}
		if index > 0 {
			route[index].PreviousSample = new((index - 1) * 10)
		}
	}

	return route
}

func curveDistance(points []segment.Point) float64 {
	// Independent frozen distances are used for real fixtures; this synthetic builder only supplies its scale.
	const north = 111.1950802335329

	total := 0.0

	for index := 1; index < len(points); index++ {
		if points[index].Latitude != points[index-1].Latitude {
			total += north
		} else {
			total += 78.623
		}
	}

	return total
}

func TestFlatQuantizedProgressDoesNotEraseTraversedGeometryDistance(t *testing.T) {
	t.Parallel()

	definition, route := curvedTraversal()
	for index := range route {
		route[index].Progress = new(0.0)
	}

	efforts := segment.Match(definition, route)
	require.Len(t, efforts, 1)
	require.InDelta(t, definition.DistanceMeters, efforts[0].DistanceMeters, 0.1)
	require.NotNil(t, efforts[0].DurationSeconds)
}
