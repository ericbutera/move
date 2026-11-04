package segment

import (
	"time"

	"github.com/google/uuid"
)

// Reference identifies the existing definition instance, including a later
// re-upload of the same retained source. It adds no persisted version field.
type Reference struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	CreatedAt time.Time
}

func (saved SavedSegment) Reference(owner uuid.UUID) Reference {
	return Reference{ID: saved.ID, UserID: owner, CreatedAt: saved.CreatedAt}
}
