package segment

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// Reference identifies the existing definition instance, including a later
// re-upload of the same retained source. It adds no persisted version field.
type Reference struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	CreatedAt   time.Time
	SHA256      string
	Rematch     bool
	Replacement *Replacement
}

func (saved SavedSegment) Reference(owner uuid.UUID) Reference {
	return Reference{ID: saved.ID, UserID: owner, CreatedAt: saved.CreatedAt, SHA256: saved.SourceSHA256}
}

// Replacement carries only retained source references through the existing rebuild.
type Replacement struct {
	Original activity.ObjectReference
	Source   BuilderSource
}
