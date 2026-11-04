package activity

const MaxAchievementHighlights = 10

// AchievementSelection consumes earned awards in exact chronological order.
// Its count covers every award even when the display selection is full.
type AchievementSelection struct {
	Count      int
	Highlights []AchievementHighlight
}

func (selection *AchievementSelection) Add(award AchievementHighlight) {
	selection.Count++

	if len(selection.Highlights) < MaxAchievementHighlights {
		selection.Highlights = append(selection.Highlights, award)
	}
}
