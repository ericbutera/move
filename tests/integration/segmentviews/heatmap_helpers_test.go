//go:build integration

package segmentviews_test

import (
	"bytes"
	"image"
	"image/png"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func heatmapMetadata(t *testing.T, client *ent.Client, owner uuid.UUID, filter models.HeatmapRequest) models.HeatmapMetadata {
	t.Helper()
	result, err := heatmaps.New(client).Metadata(t.Context(), owner, filter)
	require.NoError(t, err)
	return result
}

func requireHeatmapCounts(t *testing.T, client *ent.Client, reference activity.Reference, count, pending int) {
	t.Helper()
	result := heatmapMetadata(t, client, reference.UserID, models.HeatmapRequest{})
	require.Equal(t, [2]int{count, pending}, [2]int{result.Count, result.Pending})
	require.Len(t, result.Locations, count)
	require.False(t, result.OverviewLimited)
}

func heatmapTile(t *testing.T, client *ent.Client, owner uuid.UUID, filter models.HeatmapRequest) []byte {
	t.Helper()
	return requestedHeatmapTile(t, client, owner, models.HeatmapTileRequest{HeatmapRequest: filter})
}

func requestedHeatmapTile(t *testing.T, client *ent.Client, owner uuid.UUID, request models.HeatmapTileRequest) []byte {
	t.Helper()
	data, err := heatmaps.New(client).Tile(t.Context(), owner, request)
	require.NoError(t, err)
	return data
}

func heatmapImage(t *testing.T, data []byte) image.Image {
	t.Helper()
	result, err := png.Decode(bytes.NewReader(data))
	require.NoError(t, err)
	return result
}
