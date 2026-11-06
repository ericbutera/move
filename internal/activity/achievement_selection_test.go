package activity_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestAchievementSelectionRetainsFullCountAndOnlyFirstTenResults(t *testing.T) {
	t.Parallel()

	awards := make([]activity.AchievementHighlight, activity.MaxAchievementHighlights+3)

	var selection activity.AchievementSelection

	for index := range awards {
		awards[index].EffortID = uuid.New()
		awards[index].PersonalRank = index%activity.MaxAchievementRank + 1
		selection.Add(awards[index])
	}

	require.Equal(t, 13, selection.Count)
	require.Equal(t, awards[:activity.MaxAchievementHighlights], selection.Highlights)
}

func TestAchievementSelectionExcludesUnrankedAndNonPodiumResults(t *testing.T) {
	t.Parallel()

	var selection activity.AchievementSelection

	for _, rank := range []int{0, -1, activity.MaxAchievementRank + 1} {
		selection.Add(activity.AchievementHighlight{PersonalRank: rank})
	}

	require.Zero(t, selection.Count)
	require.Empty(t, selection.Highlights)
}

func TestOverallAndPersonalAchievementsCoexistForTheSameEffort(t *testing.T) {
	t.Parallel()

	id := uuid.New()

	var selection activity.AchievementSelection
	selection.Add(activity.AchievementHighlight{EffortID: id, OverallRank: 1})
	selection.Add(activity.AchievementHighlight{EffortID: id, PersonalRank: 1})
	require.Equal(t, 2, selection.Count)
	require.Equal(t, 1, selection.Highlights[0].OverallRank)
	require.Equal(t, 1, selection.Highlights[1].PersonalRank)
	selection.Add(activity.AchievementHighlight{OverallRank: 11})
	require.Equal(t, 2, selection.Count)
}
