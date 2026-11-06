package activity

const (
	MaxAchievementHighlights = 10
	MaxAchievementRank       = 10
)

// AchievementSelection consumes podium results ordered by rank, exact start time and ID.
// Its count covers every podium result even when the display selection is full.
type AchievementSelection struct {
	Count      int
	Highlights []AchievementHighlight
}

func (selection *AchievementSelection) Add(result AchievementHighlight) {
	if result.PersonalRank < 1 || result.PersonalRank > MaxAchievementRank {
		return
	}

	selection.Count++

	if len(selection.Highlights) < MaxAchievementHighlights {
		selection.Highlights = append(selection.Highlights, result)
	}
}
