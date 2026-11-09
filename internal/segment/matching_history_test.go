package segment_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestMatchingAcceptsLocalReroutesWithoutChangingCourseOrTiming(t *testing.T) {
	t.Parallel()

	definition, route := unevenGPSRoute()
	// A short maintained diversion exceeds the ordinary 50m corridor.
	for index := 39; index <= 42; index++ {
		route[index].Longitude = 0.0008
	}

	efforts := segment.Match(definition, route)
	require.Len(t, efforts, 1)
	require.Equal(t, 0, efforts[0].FirstSample)
	require.Equal(t, 800, efforts[0].LastSample)
	require.InDelta(t, 800, *efforts[0].DurationSeconds, 1e-9)
}

func TestMatchingKeepsHistoricalBendsMissingFromSparseDefinition(t *testing.T) {
	t.Parallel()

	definition, route := unevenGPSRoute()
	for index := 1; index < len(route)-1; index++ {
		route[index].Longitude = 0.00014
		if index%2 == 0 {
			route[index].Longitude *= -1
		}
	}

	efforts := segment.Match(definition, route)
	require.Len(t, efforts, 1)
	require.Greater(t, efforts[0].DistanceMeters, definition.DistanceMeters*1.2)
	require.InDelta(t, 800, *efforts[0].DurationSeconds, 1e-9)
}

func TestMatchingRejectsSustainedParallelRoutesAndRemoteDepartures(t *testing.T) {
	t.Parallel()

	for _, remote := range []bool{false, true} {
		definition, route := unevenGPSRoute()
		for index := 1; index < len(route)-1; index++ {
			route[index].Longitude = 0.0005
		}

		if remote {
			definition, route = unevenGPSRoute()
			route[40].Longitude = 0.003
		}

		require.Empty(t, segment.Match(definition, route))
	}
}

func TestMatchingUsesGPSAcrossCounterResetsAndKeepsPauseInElapsedTime(t *testing.T) {
	t.Parallel()

	definition, route := curvedTraversal()
	for index := range route {
		route[index].Progress = new(float64(index) * 90)
		if index >= 3 {
			route[index].ProgressPart++
			route[index].Progress = new(float64(index-3) * 90)
			route[index].Time = new(route[index].Time.Add(140 * time.Second))
		}
	}

	route[4].Estimated = true
	efforts := segment.Match(definition, route)
	require.Len(t, efforts, 1)
	require.InDelta(t, 200, *efforts[0].DurationSeconds, 1e-9)
	require.InDelta(t, definition.DistanceMeters, efforts[0].DistanceMeters, 0.1)
}

func TestDropoutAfterFinishCannotExtendATightlySupportedTraversal(t *testing.T) {
	t.Parallel()

	definition, route := unevenGPSRoute()
	route[len(route)-1].Longitude = 0.0001

	last := route[len(route)-1]
	for index, north := range []float64{15, 15, 15, 0} {
		next := last
		next.Point = definition.Points[len(definition.Points)-1]
		next.Latitude += north / 111195.0802335329
		next.Sample += (index + 1) * 10
		next.Time = new(last.Time.Add(time.Duration(index+1) * time.Second))

		next.PreviousSample = new(route[len(route)-1].Sample)
		if index == 3 {
			next.PreviousSample = nil
			next.MissingGPS = true
			next.Part++
		}

		route = append(route, next)
	}

	efforts := segment.Match(definition, route)
	require.Len(t, efforts, 1)
	require.Equal(t, 800, efforts[0].LastSample)
	require.InDelta(t, 800, *efforts[0].DurationSeconds, 1e-9)
}
