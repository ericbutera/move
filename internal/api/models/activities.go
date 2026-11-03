package models

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

type ActivityListRequest struct {
	Sport  SportFilter `query:"sport"`
	Cursor string      `query:"cursor" maxLength:"512"`
	Limit  int         `query:"limit"  default:"10"    minimum:"1" maximum:"100"`
}

type ActivityDetailRequest struct {
	ID uuid.UUID `path:"id"`
}

type ActivityListResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         activity.Page
}

type ActivityDetailResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         activity.Saved
}

type ActivityRouteResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         activity.Route
}

func (request ActivityListRequest) PageRequest() activity.PageRequest {
	return activity.PageRequest{Cursor: request.Cursor, Limit: request.Limit, Sport: activity.Sport(request.Sport)}
}
