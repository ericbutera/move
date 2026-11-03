package models

import (
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/google/uuid"
)

const AnalysisPageSize = 25

// AnalysisRequest pages independent detail lists against one selected recording.
type AnalysisRequest struct {
	ID          uuid.UUID `path:"id"`
	EffortPage  int       `query:"effort_page"  default:"1"    minimum:"1" maximum:"10000"`
	LapPage     int       `query:"lap_page"     default:"1"    minimum:"1" maximum:"10000"`
	RecordingID string    `query:"recording_id" maxLength:"36"`
}

func (request AnalysisRequest) Prepare() (AnalysisRequest, error) {
	if request.EffortPage == 0 {
		request.EffortPage = 1
	}

	if request.LapPage == 0 {
		request.LapPage = 1
	}

	if request.EffortPage < 1 || request.LapPage < 1 || request.EffortPage > 10000 || request.LapPage > 10000 {
		return request, pagination.ErrInvalidCursor
	}

	return request, nil
}
