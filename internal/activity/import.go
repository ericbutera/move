// Package activity defines the shared activity ingestion contract.
package activity

import "github.com/google/uuid"

// Import is the shared workflow payload for manual uploads, extracted archive entries and Strava.
// RawActivity identifies the saved bytes by bucket URI; file bytes stay out of Temporal history.
// SHA256 is calculated when the RawActivity is written, not reverified by workflows.
type Import struct {
	Source   string `json:"source,omitempty"    example:"strava" doc:"Input origin, such as file or strava."`
	SourceID string `json:"source_id,omitempty" example:"12345"  doc:"Producer activity ID, stable across updates."`

	UserID      uuid.UUID
	RawActivity string
	SHA256      string
	// OriginalFilename is optional source metadata, independent of the hashed storage key.
	OriginalFilename string
	Metadata         *ObjectReference `json:"metadata,omitempty"`
}
