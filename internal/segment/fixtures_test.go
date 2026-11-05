package segment_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	"github.com/stretchr/testify/require"
)

func TestRealSegmentCurvesAndDistances(t *testing.T) {
	t.Parallel()

	facts := fixtures.SegmentGeometry(t)
	sources := fixtures.Files(t, "segments")
	require.Len(t, facts, len(sources))

	for _, source := range sources {
		t.Run(source.File, func(t *testing.T) {
			t.Parallel()

			value, err := segment.Decode(t.Context(), filepath.Base(source.File),
				fixtures.Read(t, source))
			require.NoError(t, err)

			fact, found := facts[source.File]
			require.True(t, found)
			require.Equal(t, source.Title, value.Title)
			require.Len(t, value.Points, source.GPS)
			assertPointDistances(t, value)
			require.Equal(t, fact.SHA256, geometryHash(value.Points), "full curve or source order changed")
			require.InDelta(t, fact.DistanceM, value.DistanceMeters, 0.001)
			require.Greater(t, value.DistanceMeters, fact.EndpointDistanceM, "do not measure only the endpoints")
		})
	}
}

func geometryHash(points []segment.Point) string {
	data := make([]string, 0, len(points))

	for _, point := range points {
		elevation := "null"
		if point.Elevation != nil {
			elevation = strconv.FormatFloat(*point.Elevation, 'f', 7, 64)
		}

		data = append(data, fmt.Sprintf("%.7f,%.7f,%s\n", point.Latitude, point.Longitude, elevation))
	}

	digest := sha256.Sum256([]byte(strings.Join(data, "")))

	return hex.EncodeToString(digest[:])
}

func assertPointDistances(t *testing.T, value segment.Definition) {
	t.Helper()
	require.Zero(t, value.Points[0].DistanceMeters)
	require.InDelta(t, value.DistanceMeters, value.Points[len(value.Points)-1].DistanceMeters, 0)

	for index := 1; index < len(value.Points); index++ {
		require.GreaterOrEqual(t, value.Points[index].DistanceMeters, value.Points[index-1].DistanceMeters)
	}
}
