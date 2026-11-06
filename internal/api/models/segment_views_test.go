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
	require.Equal(t, models.SegmentSortRecent, prepared.Sort)
	require.NoError(t, models.ValidateDateRange("2026-01-01T00:00:00Z", "2027-01-01T00:00:00Z"))
	require.Error(t, models.ValidateDateRange("2027-01-01T00:00:00Z", "2026-01-01T00:00:00Z"))
	require.NoError(t, (models.HeatmapTileRequest{Z: 1, X: 1, Y: 0}).Validate())
	require.Error(t, (models.HeatmapTileRequest{Z: 1, X: 2, Y: 0}).Validate())
	require.Error(t, (models.HeatmapTileRequest{Z: 21}).Validate())
	require.Error(t, (models.HeatmapRequest{Sport: "invented"}).Validate())
}

func TestGlobalLeaderboardRequestUsesItsOwnPopulation(t *testing.T) {
	t.Parallel()

	request, err := (models.SegmentEffortsRequest{Sort: "overall"}).Prepare()
	require.NoError(t, err)
	require.Equal(t, models.SegmentSortOverall, request.Sort)
	require.Equal(t, 1, request.Page)

	_, err = (models.SegmentEffortsRequest{Sort: "overall", From: "2026-01-01T00:00:00Z"}).Prepare()
	require.ErrorIs(t, err, segment.ErrInvalid)
}

func TestEffortSortSchemaAndPreparationShareTheSupportedVocabulary(t *testing.T) {
	t.Parallel()

	for _, sort := range []models.SegmentEffortSort{models.SegmentSortRecent, models.SegmentSortFastest, models.SegmentSortAwards, models.SegmentSortOverall} {
		prepared, err := (models.SegmentEffortsRequest{Sort: sort, Page: 10000}).Prepare()
		require.NoError(t, err)
		require.Equal(t, sort, prepared.Sort)
	}

	schema := models.SegmentEffortSort("").Schema(nil)
	require.Equal(t, []any{"recent", "fastest", "awards", "overall"}, schema.Enum)

	for _, request := range []models.SegmentEffortsRequest{
		{Sort: "invalid"},
		{Sort: "Recent"},
		{Sort: "recent "},
		{Page: -1},
		{Page: 10001},
		{From: "invalid"},
		{From: "2026-01-02T00:00:00Z", To: "2026-01-01T00:00:00Z"},
		{Sort: models.SegmentSortOverall, To: "2026-01-01T00:00:00Z"},
	} {
		_, err := request.Prepare()
		require.ErrorIs(t, err, segment.ErrInvalid)
	}
}
