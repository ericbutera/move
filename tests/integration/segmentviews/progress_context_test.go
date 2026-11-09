//go:build integration

package segmentviews_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestProgressContextUsesAllHistoryAndSavedDailyBests(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first, second := fixture.record(t, 1, 40, "a"), fixture.record(t, 2, 30, "b")
	third, fourth := fixture.record(t, 3, 20, "c"), fixture.record(t, 4, 45, "e")
	id := fixture.segment(t, "d", first, second, third, fourth)
	for index, date := range []string{"2026-01-05T12:00:00Z", "2026-01-12T12:00:00Z", "2026-02-03T12:00:00Z", "2026-01-05T13:00:00Z"} {
		instant, err := time.Parse(time.RFC3339, date)
		require.NoError(t, err)
		_, err = fixture.client.ExecContext(t.Context(), "UPDATE segment_efforts SET started_at=$1 WHERE activity_id=$2", instant, []uuid.UUID{first.ID, second.ID, third.ID, fourth.ID}[index])
		require.NoError(t, err)
	}
	require.NoError(t, segmentviews.New(fixture.client).CreateStandings(t.Context(), fixture.owner, id))
	day := readProgress(t, fixture, models.SegmentProgressRequest{ID: id, Range: "day", Date: "2026-01-12"})
	require.Len(t, day.Points, 1)
	require.NotNil(t, day.ContextCalculatedAt)
	require.InDelta(t, 200.0/3, *day.Points[0].Percentile, 1e-9)
	require.InDelta(t, 30, *day.Points[0].DailyBestSeconds, 1e-9)
	month := readProgress(t, fixture, models.SegmentProgressRequest{ID: id, Range: "month", Date: "2026-01-05"})
	require.Len(t, month.Points, 3)
	require.InDelta(t, 40, *month.Points[1].DailyBestSeconds, 1e-9)
	require.InDelta(t, 40, *month.Points[2].DailyBestSeconds, 1e-9)
	require.InDelta(t, 100.0/3, *month.Points[1].DailyBestPercentile, 1e-9)
	require.InDelta(t, 100.0/3, *month.Points[2].DailyBestPercentile, 1e-9)
	require.InDelta(t, 0, *month.Points[1].Percentile, 1e-9)
	all := readProgress(t, fixture, models.SegmentProgressRequest{ID: id, Range: "all"})
	require.InDelta(t, 100, *all.Points[0].Percentile, 1e-9)
	year := readProgress(t, fixture, models.SegmentProgressRequest{ID: id, Range: "year", Date: "2026-01-05"})
	require.InDelta(t, 200.0/3, *year.Points[1].Percentile, 1e-9)
}

func TestProgressContextDoesNotRepairOlderHistoryOnRead(t *testing.T) {
	t.Parallel()
	fixture, id := progressHistory(t)
	_, err := fixture.client.ExecContext(t.Context(), "UPDATE segment_standings SET percentile=NULL WHERE segment_id=$1", id)
	require.NoError(t, err)
	_, err = fixture.client.ExecContext(t.Context(), "DELETE FROM segment_period_bests WHERE segment_id=$1 AND grain='day'", id)
	require.NoError(t, err)
	_, err = fixture.client.ExecContext(t.Context(), "UPDATE segment_summaries SET progress_context_calculated_at=NULL WHERE segment_id=$1", id)
	require.NoError(t, err)
	request := models.SegmentProgressRequest{ID: id, Range: "month", Date: "2026-01-05"}
	page := readProgress(t, fixture, request)
	require.Nil(t, page.ContextCalculatedAt)
	require.Len(t, page.Points, 2)
	require.Nil(t, page.Points[0].Percentile)
	require.Nil(t, page.Points[0].DailyBestSeconds)
	require.NoError(t, segmentviews.New(fixture.client).CreateStandings(t.Context(), fixture.owner, id))
	rebuilt := readProgress(t, fixture, request)
	require.NotNil(t, rebuilt.ContextCalculatedAt)
	require.NotNil(t, rebuilt.Points[0].Percentile)
	require.NotNil(t, rebuilt.Points[0].DailyBestSeconds)
}
