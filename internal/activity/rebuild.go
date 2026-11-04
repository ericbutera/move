package activity

import "github.com/google/uuid"

// Replacement retains the exact source and expected selection while creating a new snapshot.
type Replacement struct {
	Source      Import
	Expected    Reference
	RecordingID uuid.UUID
}
