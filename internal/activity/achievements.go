package activity

import "github.com/google/uuid"

// AchievementHighlight is a saved earned award, independent of today's standings.
type AchievementHighlight struct {
	EffortID     uuid.UUID `json:"effort_id"`
	SegmentID    uuid.UUID `json:"segment_id"`
	SegmentTitle string    `json:"segment_title"`
	Kind         string    `json:"kind"          enum:"first,personal-best,matched-best"`
}
