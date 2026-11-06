package models

import (
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/google/uuid"
)

type ActivitySegmentsRequest struct {
	ID          uuid.UUID `path:"id"`
	Page        int       `query:"page"         default:"1"    minimum:"1" maximum:"10000"`
	RecordingID string    `query:"recording_id" maxLength:"36"`
}

func (request ActivitySegmentsRequest) Prepare() (ActivitySegmentsRequest, error) {
	if request.Page == 0 {
		request.Page = 1
	}

	if request.Page < 1 || request.Page > 10000 {
		return request, pagination.ErrInvalidCursor
	}

	if request.RecordingID != "" {
		if _, err := uuid.Parse(request.RecordingID); err != nil {
			return request, pagination.ErrInvalidCursor
		}
	}

	return request, nil
}

type ActivitySegmentRunsRequest struct {
	ActivitySegmentsRequest

	SegmentID uuid.UUID `path:"segment_id"`
}

type ActivitySegmentGroup struct {
	EarnedPersonalRank  *int       `json:"earned_personal_rank"  minimum:"1"                 maximum:"10"`
	Award               *string    `json:"award"`
	SegmentID           uuid.UUID  `json:"segment_id"`
	Title               string     `json:"title"`
	Starred             bool       `json:"starred"`
	EffortCount         int        `json:"effort_count"`
	BestEffortID        *uuid.UUID `json:"best_effort_id"`
	BestDurationSeconds *float64   `json:"best_duration_seconds"`
	PersonalRank        *int       `json:"personal_rank"`
	PeakHeartRateBPM    *float64   `json:"peak_heart_rate_bpm"`
	Trend               *string    `json:"trend"                 enum:"faster,slower,steady"`
}

type ActivitySegmentGroups struct {
	RecordingID     uuid.UUID              `json:"recording_id"`
	RecordingSHA256 string                 `json:"recording_sha256"`
	Status          string                 `json:"status"           enum:"pending,ready,empty,failed"`
	Error           *string                `json:"error,omitempty"`
	Total           int                    `json:"total"`
	Page            int                    `json:"page"`
	PerPage         int                    `json:"per_page"`
	Groups          []ActivitySegmentGroup `json:"groups"           nullable:"false"`
}

type ActivitySegmentRuns struct {
	RecordingID     uuid.UUID               `json:"recording_id"`
	RecordingSHA256 string                  `json:"recording_sha256"`
	Status          string                  `json:"status"           enum:"pending,ready,empty,failed"`
	Error           *string                 `json:"error,omitempty"`
	Total           int                     `json:"total"`
	Page            int                     `json:"page"`
	PerPage         int                     `json:"per_page"`
	Efforts         []ActivitySegmentEffort `json:"efforts"          nullable:"false"`
}

type ActivitySegmentGroupsResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         ActivitySegmentGroups
}

type ActivitySegmentRunsResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         ActivitySegmentRuns
}
