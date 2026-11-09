package models

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrWorkflowFilter      = errors.New("invalid workflow filters")
	ErrWorkflowNotFound    = errors.New("workflow run not found")
	ErrWorkflowUnavailable = errors.New("workflow history is temporarily unavailable")
)

type CursorPagination struct {
	Page       int    `json:"page"`
	PerPage    int    `json:"per_page"`
	NextCursor string `json:"next_cursor,omitempty"`
}

type WorkflowListRequest struct {
	PageRequest

	Cursor          string    `query:"cursor"           maxLength:"32768"`
	Category        string    `query:"category"         enum:",bulk,strava,reprocess,segments"`
	Status          string    `query:"status"           enum:",running,completed,failed,canceled,terminated,continued_as_new,timed_out"`
	WorkflowID      string    `query:"workflow_id"      maxLength:"1000"`
	UserID          uuid.UUID `query:"user_id"          required:"false"`
	Provider        string    `query:"provider"         enum:",strava,garmin"`
	StartedAfter    string    `query:"started_after"    maxLength:"35"`
	StartedBefore   string    `query:"started_before"   maxLength:"35"`
	IncludeChildren bool      `query:"include_children" default:"false"`
}

type WorkflowRunRequest struct {
	WorkflowID string    `path:"workflow_id" minLength:"1" maxLength:"1000"`
	RunID      uuid.UUID `path:"run_id"`
}

type WorkflowHistoryRequest struct {
	WorkflowRunRequest
	PageRequest

	Cursor string `query:"cursor" maxLength:"32768"`
}

type WorkflowReference struct {
	WorkflowID string `json:"workflow_id"`
	RunID      string `json:"run_id"`
}

type WorkflowRun struct {
	WorkflowReference

	Namespace       string             `json:"namespace"`
	Type            string             `json:"type"`
	Category        string             `json:"category"`
	Status          string             `json:"status"`
	UserID          string             `json:"user_id,omitempty"`
	UserName        string             `json:"user_name,omitempty"`
	Provider        string             `json:"provider,omitempty"`
	StartedAt       time.Time          `json:"started_at"`
	ClosedAt        *time.Time         `json:"closed_at,omitempty"`
	DurationSeconds int64              `json:"duration_seconds"`
	TemporalURL     string             `json:"temporal_url,omitempty"`
	Parent          *WorkflowReference `json:"parent,omitempty"`
}

type WorkflowPage struct {
	CursorPagination

	Executions            []WorkflowRun `json:"executions"              nullable:"false"`
	OwnerFiltersAvailable bool          `json:"owner_filters_available"`
}

type WorkflowProgress struct {
	Processed int    `json:"processed"`
	Failed    int    `json:"failed"`
	Skipped   int    `json:"skipped"`
	Phase     string `json:"phase,omitempty"`
}

type WorkflowDetails struct {
	WorkflowRun

	HistoryLength   int64               `json:"history_length"`
	PendingChildren []WorkflowReference `json:"pending_children"   nullable:"false"`
	Progress        *WorkflowProgress   `json:"progress,omitempty"`
}

type WorkflowEvent struct {
	ID    int64              `json:"id"`
	Type  string             `json:"type"`
	Time  time.Time          `json:"time"`
	Child *WorkflowReference `json:"child,omitempty"`
}

type WorkflowHistoryPage struct {
	CursorPagination

	Events []WorkflowEvent `json:"events" nullable:"false"`
}

type WorkflowListResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         WorkflowPage
}

type WorkflowDetailsResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         WorkflowDetails
}

type WorkflowHistoryResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         WorkflowHistoryPage
}
