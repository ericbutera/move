package activity_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestAchievementSelectionRetainsFullCountAndOnlyFirstTenAwards(t *testing.T) {
	t.Parallel()

	awards := make([]activity.AchievementHighlight, activity.MaxAchievementHighlights+3)

	var selection activity.AchievementSelection

	for index := range awards {
		awards[index].EffortID = uuid.New()
		selection.Add(awards[index])
	}

	require.Equal(t, 13, selection.Count)
	require.Equal(t, awards[:activity.MaxAchievementHighlights], selection.Highlights)
}
