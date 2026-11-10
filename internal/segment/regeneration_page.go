package segment

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

const RegenerationPageSize = 25

// RegenerationPage is a frozen, bounded set of selected recording identities.
type RegenerationPage struct {
	Definition Reference
	Activities []activity.Reference
}

func (page RegenerationPage) Validate() error {
	if len(page.Activities) == 0 || len(page.Activities) > RegenerationPageSize || !validRegenerationDefinition(page.Definition) {
		return ErrInvalidReference
	}

	seen := map[uuid.UUID]bool{}
	for _, reference := range page.Activities {
		if reference.ID == uuid.Nil || reference.UserID == uuid.Nil || reference.RecordingID == uuid.Nil || reference.SHA256 == "" || seen[reference.ID] {
			return ErrInvalidReference
		}

		seen[reference.ID] = true
	}

	return nil
}

func validRegenerationDefinition(reference Reference) bool {
	return reference.ID != uuid.Nil && reference.UserID != uuid.Nil && !reference.CreatedAt.IsZero() && reference.SHA256 != "" && reference.Rematch && reference.Replacement == nil
}

// RegenerationHistory checkpoints matching and per-rider publication separately.
type RegenerationHistory struct {
	Definition    Reference
	ActivityAfter uuid.UUID
	RiderAfter    uuid.UUID
	Started       bool
	Publishing    bool
	Failed        bool
	Checked       int
}

// RegenerationHighlights checkpoints the final batch-wide activity publication.
type RegenerationHighlights struct {
	Segments      []uuid.UUID
	Riders        []uuid.UUID
	OwnerAfter    uuid.UUID
	Owner         uuid.UUID
	ActivityAfter uuid.UUID
}

func (state RegenerationHistory) Validate() error {
	if !validRegenerationDefinition(state.Definition) {
		return ErrInvalidReference
	}

	return nil
}
