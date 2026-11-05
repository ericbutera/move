package models

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// ActivityMap is a single selected-recording snapshot for every displayed layer.
type ActivityMap struct {
	RecordingID     uuid.UUID        `json:"recording_id"`
	RecordingSHA256 string           `json:"recording_sha256"`
	Route           activity.Route   `json:"route"`
	Segments        ActivityMapLayer `json:"segments"`
	Climbs          ActivityMapLayer `json:"climbs"`
}
type ActivityMapLayer struct {
	Status string `json:"status" enum:"pending,ready,empty,unavailable,failed"`

	UnavailableReason string               `json:"unavailable_reason,omitempty" enum:"point_limit,part_limit"`
	Error             *string              `json:"error,omitempty"`
	Overlays          []ActivityMapOverlay `json:"overlays"                     nullable:"false"`
}
type ActivityMapOverlay struct {
	ID          uuid.UUID            `json:"id"`
	Title       string               `json:"title"`
	EffortCount int                  `json:"effort_count"`
	Sequence    int                  `json:"sequence"`
	Parts       []activity.RoutePart `json:"parts"        nullable:"false"`
}
type ActivityMapResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         ActivityMap
}
