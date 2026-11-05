//go:build integration

package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	"github.com/stretchr/testify/require"
)

func requireNativeHeatmap(t *testing.T, client *ent.Client, reference activity.Reference, route activity.Route) {
	t.Helper()
	repository := heatmaps.New(client)
	require.NoError(t, repository.Prepare(t.Context(), reference))
	metadata, err := repository.Metadata(t.Context(), reference.UserID, models.HeatmapRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, metadata.Count)
	require.Zero(t, metadata.Pending)
	first := route.Parts[0].Points[0]
	west, south, east, north := first.Longitude, first.Latitude, first.Longitude, first.Latitude
	points := 0
	for _, part := range route.Parts {
		points += len(part.Points)
		for _, point := range part.Points {
			west, south = min(west, point.Longitude), min(south, point.Latitude)
			east, north = max(east, point.Longitude), max(north, point.Latitude)
		}
	}
	require.InDeltaSlice(t, []float64{west, south, east, north},
		[]float64{*metadata.West, *metadata.South, *metadata.East, *metadata.North}, 1e-9)
	rows, err := client.QueryContext(t.Context(),
		"SELECT ST_SRID(route),ST_NumGeometries(route),ST_NPoints(route) FROM heatmap_contributions WHERE activity_id=$1", reference.ID)
	require.NoError(t, err)
	defer func() { require.NoError(t, rows.Close()) }()
	require.True(t, rows.Next())
	var srid, partCount, pointCount int
	require.NoError(t, rows.Scan(&srid, &partCount, &pointCount))
	require.Equal(t, []int{3857, len(route.Parts), points}, []int{srid, partCount, pointCount})
	require.NoError(t, rows.Err())
}
