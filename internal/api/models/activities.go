package models

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

type ActivityListRequest struct {
	Cursor string `query:"cursor" maxLength:"512"`
	Limit  int    `query:"limit"  default:"25"    minimum:"1" maximum:"100"`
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
