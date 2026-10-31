package activities

import (
	"time"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
)

// Cursor follows the saved activity ordering: start descending, then ID descending.
type Cursor struct {
	Start time.Time `json:"start"`
	ID    uuid.UUID `json:"id"`
}

func (cursor Cursor) Valid() bool { return !cursor.Start.IsZero() && cursor.ID != uuid.Nil }

type ActivityFilters struct {
	ActivityType activitytypes.Type
}

type ActivityQuery struct {
	pagination.CursorParams[Cursor]

	Filters ActivityFilters
}
