package models_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestComparisonKeepsSelectionOrderAndRejectsAmbiguousOrUnboundedIDs(t *testing.T) {
	t.Parallel()

	first, second := uuid.New(), uuid.New()
	request := models.SegmentComparisonRequest{Efforts: first.String() + "," + second.String()}
	ids, err := request.IDs()
	require.NoError(t, err)
	require.Equal(t, []uuid.UUID{first, second}, ids)

	for _, input := range []string{
		"", "bad-id", first.String() + "," + first.String(),
		strings.Repeat(first.String()+",", 8) + second.String(),
	} {
		_, err := (models.SegmentComparisonRequest{Efforts: input}).IDs()
		require.ErrorIs(t, err, segment.ErrInvalid)
	}
}

func TestSavedSurfaceRequestsValidateDatesPagesAndTileCoordinates(t *testing.T) {
	t.Parallel()

	prepared, err := (models.SegmentEffortsRequest{}).Prepare()
	require.NoError(t, err)
	require.Equal(t, 1, prepared.Page)
	require.Equal(t, "recent", prepared.Sort)
	require.NoError(t, models.ValidateDateRange("2026-01-01T00:00:00Z", "2027-01-01T00:00:00Z"))
	require.Error(t, models.ValidateDateRange("2027-01-01T00:00:00Z", "2026-01-01T00:00:00Z"))
	require.NoError(t, (models.HeatmapTileRequest{Z: 1, X: 1, Y: 0}).Validate())
	require.Error(t, (models.HeatmapTileRequest{Z: 1, X: 2, Y: 0}).Validate())
	require.Error(t, (models.HeatmapTileRequest{Z: 21}).Validate())
	require.Error(t, (models.HeatmapRequest{Sport: "invented"}).Validate())
}
