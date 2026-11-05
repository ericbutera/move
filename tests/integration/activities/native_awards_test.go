//go:build integration

package activities_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/storage/segmentviews"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// The native matching matrix already pins every source window; extend every matched
// City Climbing definition through saved ranks and chronological awards once.
func assertNativeAwards(t *testing.T, client *ent.Client, reference activity.Reference, analysis models.ActivityAnalysis) {
	t.Helper()
	grouped := map[uuid.UUID][]models.ActivitySegmentEffort{}
	for _, effort := range analysis.SegmentEfforts {
		grouped[effort.SegmentID] = append(grouped[effort.SegmentID], effort)
	}
	views := segmentviews.New(client)
	podiumCount := 0
	for id, efforts := range grouped {
		require.NoError(t, views.CreateStandings(t.Context(), reference.UserID, id))
		require.NoError(t, views.CreateAchievements(t.Context(), reference.UserID, id))
		page, err := views.Efforts(t.Context(), reference.UserID, models.SegmentEffortsRequest{ID: id, Page: 1, Sort: "fastest"})
		require.NoError(t, err)
		require.Equal(t, len(efforts), page.Total)
		require.Equal(t, new(1), page.Efforts[0].Rank)
		saved, err := segments.New(client).Get(t.Context(), reference.UserID, id)
		require.NoError(t, err)
		require.NotNil(t, saved.Statistics)
		require.Equal(t, len(efforts), saved.Statistics.EffortCount)
		require.Equal(t, page.Efforts[0].DurationSeconds, saved.Statistics.BestSeconds)
		assertNativeFirstAward(t, efforts, page)
		for _, effort := range page.Efforts {
			if effort.Rank != nil && *effort.Rank <= activity.MaxAchievementRank {
				podiumCount++
			}
		}
		require.NoError(t, views.CreateStandings(t.Context(), reference.UserID, id))
		require.NoError(t, views.CreateAchievements(t.Context(), reference.UserID, id))
		again, err := views.Efforts(t.Context(), reference.UserID, models.SegmentEffortsRequest{ID: id, Page: 1, Sort: "fastest"})
		require.NoError(t, err)
		require.Equal(t, page, again)
	}
	require.NoError(t, activities.NewRepository(client).CreateAchievementSummaries(t.Context(), []activity.Reference{reference}))
	saved, err := activities.NewRepository(client).Detail(t.Context(), reference.UserID, reference.ID)
	require.NoError(t, err)
	require.Equal(t, new(podiumCount), saved.AchievementCount)
	require.Len(t, saved.AchievementHighlights, min(podiumCount, activity.MaxAchievementHighlights))
	assertNativeGroups(t, client, reference)
}

func assertNativeFirstAward(t *testing.T, efforts []models.ActivitySegmentEffort, page models.SegmentEffortPage) {
	t.Helper()
	first := efforts[0]
	for _, effort := range efforts {
		if effort.FirstSample < first.FirstSample {
			first = effort
		}
	}
	count := 0
	for _, effort := range page.Efforts {
		if effort.Award != nil && *effort.Award == segment.AwardFirst {
			require.Equal(t, first.ID, effort.ID)
			count++
		}
	}
	require.Equal(t, 1, count)
}
