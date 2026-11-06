//go:build integration

package segmentviews_test

import (
	"strconv"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestExplicitAchievementRepairReconstructsRecordedHistoryAndFreezesItsResults(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	newer, older := fixture.record(t, 2, 20, "a"), fixture.record(t, 1, 30, "b")
	definition := fixture.segment(t, "d", newer, older)
	require.Equal(t, map[uuid.UUID]string{newer.ID: segment.AwardFirst, older.ID: segment.AwardSecondBest}, readAwardKinds(t, fixture.client, fixture.owner, definition))
	views := segmentviews.New(fixture.client)
	require.NoError(t, views.RebuildEarnedAwards(t.Context(), fixture.owner, definition))
	expected := map[uuid.UUID]string{older.ID: segment.AwardFirst, newer.ID: segment.AwardPersonalBest}
	require.Equal(t, expected, readAwardKinds(t, fixture.client, fixture.owner, definition))
	before := readAwardFacts(t, fixture.client, definition)
	require.NoError(t, views.RebuildEarnedAwards(t.Context(), fixture.owner, definition))
	require.Equal(t, before, readAwardFacts(t, fixture.client, definition))
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), newer, definition))
	fixture.refresh(t, definition)
	require.Equal(t, expected, readAwardKinds(t, fixture.client, fixture.owner, definition))
}

func TestUserAchievementRepairAndHighlightResetLeaveOtherOwnersUntouched(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	other := fixture
	other.owner = teststorage.User(t, fixture.client)
	target, control := fixture.record(t, 1, 30, "a"), other.record(t, 1, 20, "a")
	definition, controlDefinition := fixture.segment(t, "d", target), other.segment(t, "d", control)
	publishActivityAchievements(t, fixture, target)
	publishActivityAchievements(t, other, control)
	saved := readActivityAchievements(t, other, control)
	awards := readAwardFacts(t, fixture.client, controlDefinition)
	views := segmentviews.New(fixture.client)
	require.NoError(t, views.RebuildEarnedAwards(t.Context(), other.owner, definition))
	require.NoError(t, views.RebuildEarnedAwards(t.Context(), fixture.owner, definition))
	repository := activities.NewRepository(fixture.client)
	require.NoError(t, repository.ClearAchievementSummaries(t.Context(), fixture.owner))
	require.Nil(t, readActivityAchievements(t, fixture, target).AchievementCount)
	require.Equal(t, saved, readActivityAchievements(t, other, control))
	require.Equal(t, awards, readAwardFacts(t, fixture.client, controlDefinition))
	require.ErrorIs(t, repository.ClearAchievementSummaries(t.Context(), uuid.Nil), activity.ErrInvalidReference)
	publishActivityAchievements(t, fixture, target)
	requireActivityAchievements(t, fixture, target, 1, 1)
}

func TestExplicitAchievementRepairRemovesAwardsWithoutSupportedTiming(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	reference := fixture.record(t, 1, 30, "a")
	definition := fixture.segment(t, "d", reference)
	_, err := fixture.client.ExecContext(t.Context(), "UPDATE segment_efforts SET started_at=NULL WHERE recording_id=$1", reference.RecordingID)
	require.NoError(t, err)
	require.NoError(t, segmentviews.New(fixture.client).RebuildEarnedAwards(t.Context(), fixture.owner, definition))
	require.Empty(t, readAwardKinds(t, fixture.client, fixture.owner, definition))
}

func TestPersonalRepairSavesEveryTopTenPlaceAndKeepsItAfterNewLeaderboardResults(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	references := make([]activity.Reference, 10)

	for index := range references {
		references[index] = fixture.record(t, index+1, float64((index+1)*10), strconv.FormatInt(int64(index+1), 16))
	}
	definition := fixture.segment(t, "d", references...)
	views := segmentviews.New(fixture.client)
	require.NoError(t, views.RebuildEarnedAwards(t.Context(), fixture.owner, definition))

	for index, effort := range fixture.efforts(t, definition) {
		require.Equal(t, new(index+1), effort.EarnedPersonalRank)
	}
	faster := fixture.record(t, 12, 5, "b")
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), faster, definition))
	fixture.refresh(t, definition)

	for _, effort := range fixture.efforts(t, definition) {
		if effort.ActivityID == references[3].ID {
			require.Equal(t, new(4), effort.EarnedPersonalRank)
			require.Equal(t, new(5), effort.Rank)
		}
	}
	publishActivityAchievements(t, fixture, references...)

	for index, reference := range references {
		saved := requireActivityAchievements(t, fixture, reference, 1, 1)
		require.Equal(t, index+1, saved.AchievementHighlights[0].PersonalRank)
	}
}
