//go:build integration

package segmentviews_test

import (
	"fmt"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestGlobalLeaderboardKeepsOneFastestEffortPerRiderAndImmutableActivityAwards(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first := fixture.record(t, 1, 40, "a")
	definition := fixture.segment(t, "d", first)
	views := segmentviews.New(fixture.client)
	require.NoError(t, views.CreateOverallStandings(t.Context(), definition))
	before := readActivityAchievements(t, fixture, first)
	require.Equal(t, 1, before.AchievementHighlights[0].OverallRank)

	other := teststorage.User(t, fixture.client)
	rival := publish(t, fixture.client, other, 2, 30, "b")
	require.NoError(t, segments.New(fixture.client).MatchActivity(t.Context(), rival))
	require.NoError(t, views.CreateOverallStandings(t.Context(), definition))
	page, err := views.Efforts(t.Context(), fixture.owner, models.SegmentEffortsRequest{ID: definition, Sort: "overall", Page: 1})
	require.NoError(t, err)
	require.Len(t, page.Efforts, 2)
	require.Equal(t, 1, *page.Efforts[0].OverallRank)
	require.False(t, page.Efforts[0].IsOwner)
	require.Equal(t, uuid.Nil, page.Efforts[0].ActivityID)
	require.Empty(t, page.Efforts[0].Points)
	require.Nil(t, page.Efforts[0].Award)

	faster := fixture.record(t, 3, 20, "c")
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), faster, definition))
	require.NoError(t, views.CreateOverallStandings(t.Context(), definition))
	page, err = views.Efforts(t.Context(), fixture.owner, models.SegmentEffortsRequest{ID: definition, Sort: "overall", Page: 1})
	require.NoError(t, err)
	require.Len(t, page.Efforts, 2, "two rides from one rider occupy a single place")
	require.Equal(t, faster.ID, page.Efforts[0].ActivityID)
	require.Equal(t, before.AchievementHighlights, readActivityAchievements(t, fixture, first).AchievementHighlights)

	for index := range 10 {
		rider := teststorage.User(t, fixture.client)
		reference := publish(t, fixture.client, rider, index+4, float64(index+5), fmt.Sprintf("%x", index))
		require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), reference, definition))
	}
	require.NoError(t, views.CreateOverallStandings(t.Context(), definition))
	page, err = views.Efforts(t.Context(), other, models.SegmentEffortsRequest{ID: definition, Sort: "overall", Page: 1})
	require.NoError(t, err)
	require.Len(t, page.Efforts, 10)
	for _, effort := range page.Efforts {
		require.False(t, effort.IsOwner)
	}
	require.Equal(t, before.AchievementHighlights, readActivityAchievements(t, fixture, first).AchievementHighlights)
	require.NoError(t, views.CreateOverallStandings(t.Context(), definition), "retries retain earned awards")
	assertRivalGlobalHistory(t, fixture, rival, definition)
}

func assertRivalGlobalHistory(t *testing.T, fixture segmentHistory, rival activity.Reference, definition uuid.UUID) {
	t.Helper()
	saved, err := activities.NewRepository(fixture.client).Get(t.Context(), rival.UserID, rival.ID)
	require.NoError(t, err)
	require.Equal(t, 1, *saved.AchievementCount)
	require.Equal(t, 1, saved.AchievementHighlights[0].OverallRank)
	shared, err := segments.New(fixture.client).Get(t.Context(), rival.UserID, definition)
	require.NoError(t, err)
	require.False(t, *shared.CanManage)
	private, err := segmentviews.New(fixture.client).Efforts(t.Context(), rival.UserID, models.SegmentEffortsRequest{ID: definition, Sort: "recent", Page: 1})
	require.NoError(t, err)
	require.Len(t, private.Efforts, 1)
	require.Equal(t, rival.ID, private.Efforts[0].ActivityID)
}

func TestGlobalDeletionAndRetryPreserveOtherRidersEarnedHistory(t *testing.T) {
	t.Parallel()
	fixture := newSegmentHistory(t)
	first := fixture.record(t, 1, 40, "a")
	definition := fixture.segment(t, "d", first)
	views := segmentviews.New(fixture.client)
	require.NoError(t, views.CreateOverallStandings(t.Context(), definition))
	other := teststorage.User(t, fixture.client)
	rival := publish(t, fixture.client, other, 2, 30, "b")
	require.NoError(t, segments.New(fixture.client).MatchDefinition(t.Context(), rival, definition))
	require.NoError(t, views.CreateOverallStandings(t.Context(), definition))
	require.NoError(t, activities.NewRepository(fixture.client).Delete(t.Context(), other, rival.ID))
	require.NoError(t, views.CreateOverallStandings(t.Context(), definition))
	page, err := views.Efforts(t.Context(), fixture.owner, models.SegmentEffortsRequest{ID: definition, Sort: "overall", Page: 1})
	require.NoError(t, err)
	require.Len(t, page.Efforts, 1)
	require.Equal(t, first.ID, page.Efforts[0].ActivityID)
	require.Equal(t, 1, readActivityAchievements(t, fixture, first).AchievementHighlights[0].OverallRank)
}
