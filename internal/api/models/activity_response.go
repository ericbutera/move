package models

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/pagination"
)

// Page is the HTTP activity-list body, separate from saved summaries.
type Page struct {
	Activities []activity.Saved `json:"activities"  nullable:"false"`
	NextCursor *string          `json:"next_cursor"`
}

type ActivityListResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         Page
}

type ActivityDetailResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         ActivityDetails
}

type ActivityRouteResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         activity.Route
}

func NewActivityPage(request ListRequest, rows []activity.Saved) (Page, error) {
	visible, last := pagination.Window(rows, request.Limit)

	result := Page{Activities: visible}
	if last == nil {
		return result, nil
	}

	position := ListPosition{ID: last.ID, Sport: request.Sport}
	if last.StartedAt != nil {
		position.StartedAt = new(last.StartedAt.Truncate(time.Microsecond))
	}

	next, err := pagination.EncodeCursor(position)
	if err != nil {
		return Page{}, err
	}

	result.NextCursor = &next

	return result, nil
}
