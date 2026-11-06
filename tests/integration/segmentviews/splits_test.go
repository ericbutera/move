//go:build integration

package segmentviews_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSplitFactsAndBestsPublishStableSavedResults(t *testing.T) {
	t.Parallel()
	fixture, id, _ := splitHistory(t)
	repository := segmentviews.New(fixture.client)
	before := readSplitAnalysis(t, fixture, models.SegmentSplitsRequest{ID: id, Count: 10})
	require.Equal(t, models.SplitPending, before.Status)
	require.NoError(t, repository.CreateSplitBests(t.Context(), fixture.owner, id))
	saved := readSplitAnalysis(t, fixture, models.SegmentSplitsRequest{ID: id, Count: 10})
	require.Equal(t, models.SplitReady, saved.Status)
	require.Equal(t, models.SplitReady, saved.SelectedStatus)
	require.Equal(t, 2, saved.EffortCount)
	require.Len(t, saved.Sections, 10)
	require.InDelta(t, 20, *saved.TheoreticalSeconds, 0.000001)
	require.InDelta(t, 0, *saved.Selected.AvailableSeconds, 0.000001)
	require.NoError(t, repository.CreateSplitBests(t.Context(), fixture.owner, id))
	require.Equal(t, saved.Sections, readSplitAnalysis(t, fixture, models.SegmentSplitsRequest{ID: id, Count: 10}).Sections)
}

func TestSplitReadsNeedNoSamplesOrPlaybackPointsAndKeepResultsPrivate(t *testing.T) {
	t.Parallel()
	fixture, id, _ := splitHistory(t)
	repository := segmentviews.New(fixture.client)
	require.NoError(t, repository.CreateSplitBests(t.Context(), fixture.owner, id))
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(), "LOCK TABLE activity_samples,segment_effort_points IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	result, err := repository.Splits(ctx, fixture.owner, models.SegmentSplitsRequest{ID: id, Count: 5})
	require.NoError(t, err)
	require.Equal(t, models.SplitReady, result.Status)
	private, err := repository.Splits(ctx, uuid.New(), models.SegmentSplitsRequest{ID: id, Count: 5})
	require.NoError(t, err)
	require.Equal(t, models.SplitPending, private.Status)
	require.Zero(t, private.EffortCount)
	require.Nil(t, private.TheoreticalSeconds)
	require.Nil(t, private.Selected)
	require.Empty(t, private.Sections)
}

func TestDeletingSplitWinnerWaitsForFinalizationAndPreservesOtherFacts(t *testing.T) {
	t.Parallel()
	fixture, id, references := splitHistory(t)
	repository := segmentviews.New(fixture.client)
	require.NoError(t, repository.CreateSplitBests(t.Context(), fixture.owner, id))
	mutateSource(t, fixture.client, references[0], "delete")
	pending := readSplitAnalysis(t, fixture, models.SegmentSplitsRequest{ID: id, Count: 20})
	require.Equal(t, models.SplitPending, pending.Status)
	require.Nil(t, pending.TheoreticalSeconds)
	require.NoError(t, repository.CreateSplitBests(t.Context(), fixture.owner, id))
	ready := readSplitAnalysis(t, fixture, models.SegmentSplitsRequest{ID: id, Count: 20})
	require.Equal(t, 1, ready.EffortCount)
	require.InDelta(t, 30, *ready.TheoreticalSeconds, 0.000001)
}

func splitHistory(t *testing.T) (segmentHistory, uuid.UUID, []activity.Reference) {
	t.Helper()
	fixture := newSegmentHistory(t)
	references := []activity.Reference{fixture.record(t, 1, 20, "a"), fixture.record(t, 2, 30, "b")}
	id := fixture.segment(t, "d", references...)
	return fixture, id, references
}

func readSplitAnalysis(t *testing.T, fixture segmentHistory, request models.SegmentSplitsRequest) models.SegmentSplits {
	t.Helper()
	result, err := segmentviews.New(fixture.client).Splits(t.Context(), fixture.owner, request)
	require.NoError(t, err)
	return result
}
