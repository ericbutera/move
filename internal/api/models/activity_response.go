package models

import "github.com/ericbutera/move/internal/activity"

type ActivityPage struct {
	Pagination

	Activities []activity.Saved `json:"activities" nullable:"false"`
}

type ActivityListResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         ActivityPage
}

type ActivityDetailResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         ActivityDetails
}

type ActivityRouteResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         activity.Route
}

func NewActivityPage(request ActivityListRequest, rows []activity.Saved, total int) ActivityPage {
	if rows == nil {
		rows = []activity.Saved{}
	}

	return ActivityPage{Activities: rows, Pagination: NewPagination(request.PageRequest, total)}
}
