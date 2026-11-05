//go:build integration

package segments_test

import (
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func assertStoredGeometry(t *testing.T, client *ent.Client, id uuid.UUID, expected []segment.Point) {
	t.Helper()

	rows, err := client.QueryContext(t.Context(),
		"SELECT point_no, latitude, longitude, elevation_m, distance_meters FROM segment_points WHERE segment_id = $1 ORDER BY point_no", id)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()

	index := 0
	for rows.Next() {
		var number int
		var point segment.Point
		require.NoError(t, rows.Scan(&number, &point.Latitude, &point.Longitude, &point.Elevation, &point.DistanceMeters))
		require.Equal(t, index, number)
		require.Equal(t, expected[index], point)
		index++
	}

	require.NoError(t, rows.Err())
	require.Equal(t, len(expected), index)
}
