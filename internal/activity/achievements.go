package activity

import "github.com/google/uuid"

// AchievementHighlight is a saved current personal podium result.
type AchievementHighlight struct {
	EffortID     uuid.UUID `json:"effort_id"`
	SegmentID    uuid.UUID `json:"segment_id"`
	SegmentTitle string    `json:"segment_title"`
	PersonalRank int       `json:"personal_rank" minimum:"1" maximum:"3"`
}
