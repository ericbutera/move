//go:build integration

package segmentviews_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestActivityAchievementsSaveFullCountAndBoundedStableHighlights(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 30, "a")
	for index := range 13 {
		fixture.segment(t, fmt.Sprintf("%064x", index+1), reference)
	}
	repository := activities.NewRepository(fixture.client)
	pending := readActivityAchievements(t, fixture, reference)
	require.Nil(t, pending.AchievementCount)
	require.NoError(t, repository.CreateAchievementSummaries(t.Context(), []activity.Reference{reference}))
	before := requireActivityAchievements(t, fixture, reference, 13, 10)
	require.NoError(t, repository.CreateAchievementSummaries(t.Context(), []activity.Reference{reference}))
	after := requireActivityAchievements(t, fixture, reference, 13, 10)
	require.Equal(t, before.AchievementHighlights, after.AchievementHighlights)
	requireSavedAchievementReads(t, fixture, reference)
	highlight := before.AchievementHighlights[0]
	_, err := segments.New(fixture.client).Update(t.Context(), fixture.owner, models.UpdateSegmentRequest{
		ID: highlight.SegmentID, Body: models.SegmentPatch{Title: new("Renamed segment")},
	})
	require.NoError(t, err)
	require.Equal(t, "Renamed segment", readActivityAchievements(t, fixture, reference).AchievementHighlights[0].SegmentTitle)
}

func TestActivityAchievementPublicationRejectsStaleSelections(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 30, "a")
	fixture.segment(t, "d", reference)
	publishActivityAchievements(t, fixture, reference)
	before := readActivityAchievements(t, fixture, reference)
	repository := activities.NewRepository(fixture.client)
	for _, stale := range []activity.Reference{
		{ID: reference.ID, UserID: uuid.New(), RecordingID: reference.RecordingID, SHA256: reference.SHA256},
		{ID: reference.ID, UserID: reference.UserID, RecordingID: reference.RecordingID, SHA256: strings.Repeat("f", 64)},
	} {
		require.NoError(t, repository.CreateAchievementSummaries(t.Context(), []activity.Reference{stale}))
		require.Equal(t, before, readActivityAchievements(t, fixture, reference))
	}
	mutateSource(t, fixture.client, reference, "replace")
	require.NoError(t, repository.CreateAchievementSummaries(t.Context(), []activity.Reference{reference}))
	require.Nil(t, readActivityAchievements(t, fixture, reference).AchievementCount)
}

func TestRemovingAnotherActivityPreservesTheEarnedPosition(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first, second := fixture.record(t, 1, 20, "a"), fixture.record(t, 2, 30, "b")
	definition := fixture.segment(t, "d", first, second)
	publishActivityAchievements(t, fixture, first, second)
	before := requireActivityAchievements(t, fixture, second, 1, 1)
	require.Equal(t, 2, before.AchievementHighlights[0].PersonalRank)
	mutateSource(t, fixture.client, first, "delete")
	fixture.refresh(t, definition)
	require.Equal(t, before, readActivityAchievements(t, fixture, second))
	publishActivityAchievements(t, fixture, second)
	after := requireActivityAchievements(t, fixture, second, 1, 1)
	require.Equal(t, before, after)
}

func TestRejectedDefinitionDeletionPreservesAllActivityAchievements(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	affected, unrelated := fixture.record(t, 1, 20, "a"), fixture.record(t, 2, 30, "b")
	definition := fixture.segment(t, "d", affected)
	fixture.segment(t, "e", unrelated)
	publishActivityAchievements(t, fixture, affected, unrelated)
	before := readActivityAchievements(t, fixture, unrelated)
	repository := segments.New(fixture.client)
	saved, err := repository.Get(t.Context(), fixture.owner, definition)
	require.NoError(t, err)
	require.ErrorIs(t, repository.Delete(t.Context(), saved.Reference(fixture.owner)), segment.ErrImmutable)
	requireActivityAchievements(t, fixture, affected, 1, 1)
	require.Equal(t, before, readActivityAchievements(t, fixture, unrelated))
	publishActivityAchievements(t, fixture, affected)
	requireActivityAchievements(t, fixture, affected, 1, 1)
}

func requireSavedAchievementReads(t *testing.T, fixture segmentHistory, reference activity.Reference) {
	t.Helper()
	locked, err := fixture.client.Tx(context.WithoutCancel(t.Context()))
	require.NoError(t, err)
	defer func() { require.NoError(t, locked.Rollback()) }()
	_, err = locked.ExecContext(t.Context(), "LOCK TABLE segment_standings,segment_awards,segment_efforts,activity_samples IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	repository := activities.NewRepository(fixture.client)
	detail, err := repository.Detail(ctx, fixture.owner, reference.ID)
	require.NoError(t, err)
	require.Equal(t, new(13), detail.AchievementCount)
	page, err := repository.FindPage(ctx, fixture.owner, models.ActivityListRequest{Page: 1, PerPage: 25})
	require.NoError(t, err)
	require.Len(t, page, 1)
	require.Equal(t, detail.Saved, page[0])
	_, err = repository.Detail(ctx, uuid.New(), reference.ID)
	require.ErrorIs(t, err, activity.ErrNotFound)
}

func publishActivityAchievements(t *testing.T, fixture segmentHistory, references ...activity.Reference) {
	t.Helper()
	require.NoError(t, activities.NewRepository(fixture.client).CreateAchievementSummaries(t.Context(), references))
}

func readActivityAchievements(t *testing.T, fixture segmentHistory, reference activity.Reference) models.ActivityDetails {
	t.Helper()
	saved, err := activities.NewRepository(fixture.client).Detail(t.Context(), fixture.owner, reference.ID)
	require.NoError(t, err)
	return saved
}

func requireActivityAchievements(t *testing.T, fixture segmentHistory, reference activity.Reference,
	count, highlights int,
) models.ActivityDetails {
	t.Helper()
	saved := readActivityAchievements(t, fixture, reference)
	require.Equal(t, &count, saved.AchievementCount)
	require.Len(t, saved.AchievementHighlights, highlights)
	require.NotNil(t, saved.AchievementsCalculatedAt)
	return saved
}

func TestActivityHighlightsUseEarnedResultsRatherThanCurrentPodium(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	references := []activity.Reference{
		fixture.record(t, 1, 40, "a"), fixture.record(t, 2, 30, "b"),
		fixture.record(t, 3, 20, "c"), fixture.record(t, 4, 10, "d"),
		fixture.record(t, 5, 20, "e"), fixture.record(t, 6, 15, "f"),
	}
	fixture.segment(t, "f", references...)
	publishActivityAchievements(t, fixture, references...)
	for index, rank := range []int{1, 1, 1, 1, 2, 2} {
		saved := readActivityAchievements(t, fixture, references[index])

		if rank == 0 {
			require.Equal(t, new(0), saved.AchievementCount)
			require.Empty(t, saved.AchievementHighlights)

			continue
		}

		require.Equal(t, new(1), saved.AchievementCount)
		require.Equal(t, rank, saved.AchievementHighlights[0].PersonalRank)
	}
}
