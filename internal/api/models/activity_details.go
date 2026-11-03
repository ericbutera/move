package models

import "github.com/ericbutera/move/internal/activity"

// ActivityDetails adds owner-authored metadata to the saved activity summary.
type ActivityDetails struct {
	activity.Saved

	ActivityType activity.Type `json:"activity_type" enum:"training,race"`
	Description  string        `json:"description"`
	PrivateNotes string        `json:"private_notes"`
	GearName     string        `json:"gear_name"`
}

type ActivityDeleteResponse struct {
	CacheControl string `header:"Cache-Control"`
}
