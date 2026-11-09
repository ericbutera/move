package segment

import "github.com/google/uuid"

const MaxRegenerationSegments = 1000

// Regeneration freezes an administrator's selected saved definitions for one task.
// References retain ownership and source guards; no route samples enter the task.
type Regeneration struct {
	RequestedBy uuid.UUID
	UserID      uuid.UUID
	Segments    []Reference
	Processed   int
	Failed      int
	Phase       string
	Errors      []RegenerationError
}

type RegenerationError struct {
	SegmentID uuid.UUID
	Message   string
}

func (state Regeneration) Validate() error {
	if state.RequestedBy == uuid.Nil || state.UserID == uuid.Nil || len(state.Segments) == 0 || len(state.Segments) > MaxRegenerationSegments {
		return ErrInvalidReference
	}

	seen := make(map[uuid.UUID]bool, len(state.Segments))
	for _, reference := range state.Segments {
		if reference.ID == uuid.Nil || reference.UserID != state.UserID || reference.CreatedAt.IsZero() || reference.SHA256 == "" || !reference.Rematch || reference.Replacement != nil || seen[reference.ID] {
			return ErrInvalidReference
		}

		seen[reference.ID] = true
	}

	return nil
}
