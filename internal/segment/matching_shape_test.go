package segment_test

import (
	"slices"
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestMatchingAlignsGeometryDespiteUnevenGPSDistance(t *testing.T) {
	t.Parallel()

	definition, route := unevenGPSRoute()
	efforts := segment.Match(definition, route)
	require.Len(t, efforts, 1)
	require.Equal(t, 0, efforts[0].FirstSample)
	require.Equal(t, 800, efforts[0].LastSample)
	require.Greater(t, efforts[0].DistanceMeters, definition.DistanceMeters, "do not rescale the recorded traversal")
	require.InDelta(t, 800, *efforts[0].DurationSeconds, 1e-9)
}

func TestMatchingRejectsAnInteriorDetourDespiteTheSameEndpoints(t *testing.T) {
	t.Parallel()

	definition, route := unevenGPSRoute()
	for index := 30; index < 50; index++ {
		route[index].Longitude += 0.001
	}

	require.Empty(t, segment.Match(definition, route))
}

func TestMatchingChoosesClosestEndpointsAcrossOverlappingStartVisits(t *testing.T) {
	t.Parallel()

	definition, _ := curvedTraversal()
	prelude := []segment.Point{{Latitude: 45, Longitude: -85.000064}, {Latitude: 45, Longitude: -85.000573}}
	route := observationsAlong(slices.Concat(prelude, definition.Points))
	efforts := segment.Match(definition, route)
	require.Len(t, efforts, 1)
	require.Equal(t, 20, efforts[0].FirstSample)
	require.Equal(t, 80, efforts[0].LastSample)
}

func TestMatchingRetainsAdjacentLapsWithASharedBoundary(t *testing.T) {
	t.Parallel()

	points := []segment.Point{
		{Latitude: 45, Longitude: -85},
		{Latitude: 45.001, Longitude: -85},
		{Latitude: 45.001, Longitude: -84.999},
		{Latitude: 45, Longitude: -84.999},
		{Latitude: 45, Longitude: -85},
	}
	definition := segment.Definition{Points: points, DistanceMeters: curveDistance(points)}
	route := observationsAlong(slices.Concat(points, points[1:]))
	efforts := segment.Match(definition, route)
	require.Len(t, efforts, 2)
	require.Equal(t, 40, efforts[0].LastSample)
	require.Equal(t, efforts[0].LastSample, efforts[1].FirstSample)
	require.Equal(t, 80, efforts[1].LastSample)
}

func unevenGPSRoute() (segment.Definition, []segment.Observation) {
	const metresPerDegree = 111195.0802335329

	points := make([]segment.Point, 81)
	for index := range points {
		points[index] = segment.Point{Latitude: 40 + float64(index)*25/metresPerDegree}
	}

	route := observationsAlong(points)
	for index := 1; index < 20; index++ {
		route[index].Longitude = 0.00014
		if index%2 == 0 {
			route[index].Longitude *= -1
		}
	}

	return segment.Definition{Points: points, DistanceMeters: 2000}, route
}

func TestMatchingDoesNotShortenTimingToImproveAverageShapeError(t *testing.T) {
	t.Parallel()

	definition, route := unevenGPSRoute()

	points := make([]segment.Point, 0, len(route)+2)
	for _, observation := range route {
		points = append(points, observation.Point)
	}

	points[len(points)-1].Longitude = 0.00035
	points = append(points, segment.Point{Latitude: points[len(points)-1].Latitude, Longitude: 0.00053},
		definition.Points[len(definition.Points)-1])

	efforts := segment.Match(definition, observationsAlong(points))
	require.Len(t, efforts, 1)
	require.Equal(t, 820, efforts[0].LastSample)
}
