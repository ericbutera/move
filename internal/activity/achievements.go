package activity

import "github.com/google/uuid"

// AchievementHighlight is a saved result earned by this activity.
type AchievementHighlight struct {
	EffortID     uuid.UUID `json:"effort_id"`
	SegmentID    uuid.UUID `json:"segment_id"`
	SegmentTitle string    `json:"segment_title"`
	OverallRank  int       `json:"overall_rank,omitempty"  minimum:"1" maximum:"10"`
	PersonalRank int       `json:"personal_rank,omitempty" minimum:"1" maximum:"10"`
}
