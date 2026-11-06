//go:build integration

package segmentviews_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSegmentSummaryChangesOnlyWhenStandingsPublish(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	definition := fixture.segment(t, "d", fixture.record(t, 1, 30, "a"), fixture.record(t, 2, 20, "b"))
	before := requireSummary(t, fixture, definition, 2, 2, new(20.0))
	next := fixture.record(t, 3, 10, "c")
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), next, definition))
	require.Equal(t, before, savedStatistics(t, fixture, definition), "per-activity matching leaves shared summary untouched")
	require.NoError(t, segmentviews.New(fixture.client).CreateStandings(t.Context(), fixture.owner, definition))
	requireSummary(t, fixture, definition, 3, 3, new(10.0))
	require.NoError(t, segmentviews.New(fixture.client).CreateStandings(t.Context(), fixture.owner, definition))
	requireSummary(t, fixture, definition, 3, 3, new(10.0))
}

func TestEmptyAndUntimedSummariesRemainDistinctFromMissingPublication(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	definition := createDefinition(t, fixture.client, fixture.owner)
	require.Nil(t, savedStatistics(t, fixture, definition.ID))
	views := segmentviews.New(fixture.client)
	require.NoError(t, views.CreateStandings(t.Context(), fixture.owner, definition.ID))
	requireSummary(t, fixture, definition.ID, 0, 0, nil)
	value := fixtureRecording(fixture.owner, 1, 30, "a")
	for index := range value.Samples {
		value.Samples[index].Time = nil
	}
	reference := publishValue(t, fixture.client, value)
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), reference, definition.ID))
	require.NoError(t, views.CreateStandings(t.Context(), fixture.owner, definition.ID))
	requireSummary(t, fixture, definition.ID, 1, 0, nil)
}

func TestFinalizationRefreshesSummaryAfterSourceInvalidation(t *testing.T) {
	t.Parallel()
	for _, operation := range []string{"delete", "sport", "replace"} {
		t.Run(operation, func(t *testing.T) {
			t.Parallel()
			fixture := newSegmentHistory(t)
			changed := fixture.record(t, 1, 20, "a")
			definition := fixture.segment(t, "d", changed, fixture.record(t, 2, 30, "b"))
			before := savedStatistics(t, fixture, definition)
			mutateSource(t, fixture.client, changed, operation)
			require.Equal(t, before, savedStatistics(t, fixture, definition))
			fixture.refresh(t, definition)
			requireSummary(t, fixture, definition, 1, 1, new(30.0))
		})
	}
}

func TestSegmentListAndDetailReadSavedSummaryWithoutHistoryTables(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	definition := fixture.segment(t, "d", fixture.record(t, 1, 30, "a"))
	before := savedStatistics(t, fixture, definition)
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(), "LOCK TABLE segment_efforts,segment_standings,activities,recordings,activity_samples IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	repository := segments.New(fixture.client)
	detail, err := repository.Get(ctx, fixture.owner, definition)
	require.NoError(t, err)
	require.Equal(t, before, detail.Statistics)
	page, err := repository.FindPage(ctx, fixture.owner, models.SegmentListRequest{Limit: 25})
	require.NoError(t, err)
	require.Equal(t, []segment.SavedSegment{detail}, page)
	shared, err := repository.Get(ctx, uuid.New(), definition)
	require.NoError(t, err)
	require.False(t, *shared.CanManage)
	require.Nil(t, shared.Statistics)
}

func savedStatistics(t *testing.T, fixture segmentHistory, definition uuid.UUID) *segment.Statistics {
	t.Helper()
	saved, err := segments.New(fixture.client).Get(t.Context(), fixture.owner, definition)
	require.NoError(t, err)
	return saved.Statistics
}

func requireSummary(t *testing.T, fixture segmentHistory, definition uuid.UUID,
	efforts, timed int, best *float64,
) *segment.Statistics {
	t.Helper()
	summary := savedStatistics(t, fixture, definition)
	require.NotNil(t, summary)
	require.False(t, summary.CalculatedAt.IsZero())
	require.Equal(t, &segment.Statistics{
		EffortCount: efforts, TimedEffortCount: timed, BestSeconds: best, CalculatedAt: summary.CalculatedAt,
	}, summary)
	return summary
}

func TestSummaryClearsBestAfterTheLastTimedEffortIsRemoved(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 20, "a")
	definition := fixture.segment(t, "d", reference)
	requireSummary(t, fixture, definition, 1, 1, new(20.0))
	mutateSource(t, fixture.client, reference, "delete")
	fixture.refresh(t, definition)
	requireSummary(t, fixture, definition, 0, 0, nil)
}
