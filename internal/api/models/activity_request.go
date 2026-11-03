package models

import (
	"slices"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/google/uuid"
)

// ListRequest is the activity list request used by handlers, services and repositories.
type ListRequest struct {
	Sport  SportFilter `query:"sport"`
	Cursor string      `query:"cursor" maxLength:"512"`
	Limit  int         `query:"limit"  default:"10"    minimum:"1" maximum:"100"`

	after *ListPosition
}

type ActivityDetailRequest struct {
	ID uuid.UUID `path:"id"`
}

// ListPosition binds an indexed activity position to its sport filter.
type ListPosition struct {
	StartedAt *time.Time  `json:"started_at"`
	ID        uuid.UUID   `json:"id"`
	Sport     SportFilter `json:"sport,omitempty"`
}

func (request ListRequest) Prepare() (ListRequest, error) {
	request.Limit = pagination.Limit(request.Limit, 10)
	request.after = nil

	if request.Sport != "" && !slices.Contains(activity.Sports(), activity.Sport(request.Sport)) {
		return request, activity.ErrInvalidSport
	}

	if request.Cursor == "" {
		return request, nil
	}

	var position ListPosition
	if err := pagination.DecodeCursor(request.Cursor, &position); err != nil {
		return request, err
	}

	if position.ID == uuid.Nil || position.Sport != request.Sport {
		return request, pagination.ErrInvalidCursor
	}

	request.after = &position

	return request, nil
}

func (request ListRequest) FetchLimit() int      { return request.Limit + 1 }
func (request ListRequest) After() *ListPosition { return request.after }
