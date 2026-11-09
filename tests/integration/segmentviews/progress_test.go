//go:build integration

package segmentviews_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestProgressReadsPublishedPeriodsAndEveryTimedEffort(t *testing.T) {
	t.Parallel()
	fixture, id := progressHistory(t)
	for _, test := range []struct {
		mode, date string
		total      int
	}{
		{"all", "2026-02-08", 1},
		{"year", "2026-02-08", 2},
		{"six_months", "2026-02-08", 3},
		{"month", "2026-01-05", 2},
		{"week", "2026-01-05", 1},
		{"day", "2026-01-12", 1},
	} {
		page := readProgress(t, fixture, models.SegmentProgressRequest{ID: id, Range: test.mode, Date: test.date})
		require.Equal(t, test.total, page.Total, test.mode)
		require.Len(t, page.Points, test.total, test.mode)
		require.NotNil(t, page.CalculatedAt)
	}
	year := readProgress(t, fixture, models.SegmentProgressRequest{ID: id, Range: "year", Date: "2026-02-08"})
	require.Equal(t, 20.0, year.Points[0].DurationSeconds)
	require.Equal(t, 30.0, year.Points[1].DurationSeconds)
	require.Equal(t, new(10.0), year.Points[0].ImprovementPreviousSeconds)
	request, err := (models.SegmentProgressRequest{ID: id, Range: "year", Date: "2026-02-08"}).Prepare()
	require.NoError(t, err)
	shared, err := segmentviews.New(fixture.client).Progress(t.Context(), uuid.New(), request)
	require.NoError(t, err)
	require.Empty(t, shared.Points)
	require.Nil(t, shared.CalculatedAt)
	later := readProgress(t, fixture, models.SegmentProgressRequest{ID: id, Range: "month", Date: "2026-01-05", Page: 2})
	require.Equal(t, 2, later.Total)
	require.Empty(t, later.Points)
}

func TestProgressPeriodsRemainSavedReadsAndOldHistoryNeedsExplicitPublication(t *testing.T) {
	t.Parallel()
	fixture, id := progressHistory(t)
	_, err := fixture.client.ExecContext(t.Context(), "UPDATE segment_summaries SET progress_calculated_at=NULL WHERE segment_id=$1", id)
	require.NoError(t, err)
	request := models.SegmentProgressRequest{ID: id, Range: "year", Date: "2026-02-08"}
	require.Nil(t, readProgress(t, fixture, request).CalculatedAt)
	require.NotNil(t, readProgress(t, fixture, models.SegmentProgressRequest{ID: id, Range: "all"}).CalculatedAt)
	require.NoError(t, segmentviews.New(fixture.client).CreateStandings(t.Context(), fixture.owner, id))
	saved := readProgress(t, fixture, request)
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(), "LOCK TABLE segment_efforts,segment_standings,activity_samples IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	prepared, err := request.Prepare()
	require.NoError(t, err)
	page, err := segmentviews.New(fixture.client).Progress(ctx, fixture.owner, prepared)
	require.NoError(t, err)
	require.Equal(t, saved, page)
}

func progressHistory(t *testing.T) (segmentHistory, uuid.UUID) {
	t.Helper()
	fixture := newSegmentHistory(t)
	first, second, third := fixture.record(t, 1, 40, "a"), fixture.record(t, 2, 30, "b"), fixture.record(t, 3, 20, "c")
	id := fixture.segment(t, "d", first, second, third)
	for index, date := range []string{"2026-01-05T12:00:00Z", "2026-01-12T12:00:00Z", "2026-02-03T12:00:00Z"} {
		instant, err := time.Parse(time.RFC3339, date)
		require.NoError(t, err)
		_, err = fixture.client.ExecContext(t.Context(), "UPDATE segment_efforts SET started_at=$1 WHERE activity_id=$2", instant, []uuid.UUID{first.ID, second.ID, third.ID}[index])
		require.NoError(t, err)
	}
	require.NoError(t, segmentviews.New(fixture.client).CreateStandings(t.Context(), fixture.owner, id))
	return fixture, id
}

func readProgress(t *testing.T, fixture segmentHistory, request models.SegmentProgressRequest) models.SegmentProgressPage {
	t.Helper()
	prepared, err := request.Prepare()
	require.NoError(t, err)
	page, err := segmentviews.New(fixture.client).Progress(t.Context(), fixture.owner, prepared)
	require.NoError(t, err)
	return page
}
