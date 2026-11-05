package models

import (
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/google/uuid"
)

const AnalysisPageSize = 25

// AnalysisRequest pages independent detail lists against one selected recording.
type AnalysisRequest struct {
	SessionPage int       `query:"session_page" default:"1"    minimum:"1" maximum:"10000"`
	ClimbPage   int       `query:"climb_page"   default:"1"    minimum:"1" maximum:"10000"`
	ID          uuid.UUID `path:"id"`
	EffortPage  int       `query:"effort_page"  default:"1"    minimum:"1" maximum:"10000"`
	LapPage     int       `query:"lap_page"     default:"1"    minimum:"1" maximum:"10000"`
	RecordingID string    `query:"recording_id" maxLength:"36"`
}

func (request AnalysisRequest) Prepare() (AnalysisRequest, error) {
	if request.SessionPage == 0 {
		request.SessionPage = 1
	}

	if request.ClimbPage == 0 {
		request.ClimbPage = 1
	}

	if request.EffortPage == 0 {
		request.EffortPage = 1
	}

	if request.LapPage == 0 {
		request.LapPage = 1
	}

	for _, page := range []int{request.EffortPage, request.LapPage, request.ClimbPage, request.SessionPage} {
		if page < 1 || page > 10000 {
			return request, pagination.ErrInvalidCursor
		}
	}

	return request, nil
}

// ClimbRouteRequest names a saved climb within an owned activity.
type ClimbRouteRequest struct {
	ID      uuid.UUID `path:"id"`
	ClimbID uuid.UUID `path:"climb_id"`
}
