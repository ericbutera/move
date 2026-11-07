package models

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

type AdminActivitiesRequest struct {
	AdminPageRequest

	Q      string      `query:"q"       maxLength:"255"`
	UserID uuid.UUID   `query:"user_id"`
	Source string      `query:"source"  enum:",file,strava,garmin"`
	Sport  SportFilter `query:"sport"`
}

type AdminActivity struct {
	ID          uuid.UUID      `json:"id"`
	UserID      uuid.UUID      `json:"user_id"`
	UserName    string         `json:"user_name"`
	Title       string         `json:"title"`
	Sport       activity.Sport `json:"sport"`
	Source      string         `json:"source"`
	SourceID    string         `json:"source_id"`
	Format      string         `json:"format"`
	RecordingID uuid.UUID      `json:"recording_id"`
	StartedAt   *time.Time     `json:"started_at"`
	CreatedAt   time.Time      `json:"created_at"`
}
type AdminActivitiesPage struct {
	Activities []AdminActivity `json:"activities"`
	Total      int             `json:"total"`
}
type AdminActivitiesResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         AdminActivitiesPage
}
type AdminActivityResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         AdminActivity
}
