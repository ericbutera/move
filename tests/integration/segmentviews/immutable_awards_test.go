//go:build integration

package segmentviews_test

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestOlderImportComparesWithCurrentLeaderboardWithoutRewritingNewerAwards(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	newer := fixture.record(t, 20, 20, "a")
	definition := fixture.segment(t, "d", newer)
	publishActivityAchievements(t, fixture, newer)
	before := readActivityAchievements(t, fixture, newer)
	older := fixture.record(t, 1, 10, "b")
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), older, definition))
	fixture.refresh(t, definition)
	publishActivityAchievements(t, fixture, newer, older)
	require.Equal(t, before, readActivityAchievements(t, fixture, newer))
	require.Equal(t, map[uuid.UUID]string{newer.ID: segment.AwardFirst, older.ID: segment.AwardPersonalBest}, readAwardKinds(t, fixture.client, fixture.owner, definition))
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), newer, definition))
	fixture.refresh(t, definition)
	require.Equal(t, segment.AwardFirst, readAwardKinds(t, fixture.client, fixture.owner, definition)[newer.ID])
}

func TestNonAwardDoesNotBecomeAnAchievementAfterTheFasterRideIsDeleted(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	references := make([]activity.Reference, 10)
	for index := range references {
		references[index] = fixture.record(t, index+1, float64((index+1)*10), strconv.FormatInt(int64(index+1), 16))
	}
	definition := fixture.segment(t, "d", references...)
	slower := fixture.record(t, 1, 200, "b")
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), slower, definition))
	fixture.refresh(t, definition)
	require.NotContains(t, readAwardKinds(t, fixture.client, fixture.owner, definition), slower.ID)
	mutateSource(t, fixture.client, references[0], "delete")
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), slower, definition))
	fixture.refresh(t, definition)
	require.NotContains(t, readAwardKinds(t, fixture.client, fixture.owner, definition), slower.ID)
	publishActivityAchievements(t, fixture, slower)
	requireActivityAchievements(t, fixture, slower, 0, 0)
}

func TestActivityHighlightsKeepEveryEarnedBestAfterItLeavesCurrentPodium(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first := fixture.record(t, 1, 40, "a")
	definition := fixture.segment(t, "d", first)
	for index, duration := range []float64{30, 20, 10} {
		next := fixture.record(t, index+2, duration, string(rune('b'+index)))
		require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), next, definition))
	}
	fixture.refresh(t, definition)
	publishActivityAchievements(t, fixture, first)
	saved := requireActivityAchievements(t, fixture, first, 1, 1)
	require.Equal(t, 1, saved.AchievementHighlights[0].PersonalRank)
	require.Equal(t, segment.AwardFirst, readAwardKinds(t, fixture.client, fixture.owner, definition)[first.ID])
}

func TestConcurrentImportsCompareAndSaveAwardsUnderTheExistingDefinitionLock(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first, second := fixture.record(t, 1, 20, "a"), fixture.record(t, 2, 10, "b")
	definition := createDefinition(t, fixture.client, fixture.owner)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	failures := make(chan error, 2)
	for _, reference := range []activity.Reference{first, second} {
		go func() { failures <- segments.New(fixture.client).MatchDefinition(ctx, reference, definition.ID) }()
	}
	for range 2 {
		require.NoError(t, <-failures)
	}
	fixture.refresh(t, definition.ID)
	firstAwards := 0
	for _, kind := range readAwardKinds(t, fixture.client, fixture.owner, definition.ID) {
		if kind == segment.AwardFirst {
			firstAwards++
		}
	}
	require.Equal(t, 1, firstAwards)
}
