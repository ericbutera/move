package models

import (
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type SegmentYearlyRequest struct {
	ID   uuid.UUID `path:"id"`
	Page int       `query:"page" default:"1" minimum:"1" maximum:"10000"`
}

func (request SegmentYearlyRequest) Prepare() (SegmentYearlyRequest, error) {
	if request.Page == 0 {
		request.Page = 1
	}

	if request.Page < 1 || request.Page > 10000 {
		return request, segment.ErrInvalid
	}

	return request, nil
}

type SegmentYearlyPage struct {
	Years        []segment.YearlyBest `json:"years"         nullable:"false"`
	Total        int                  `json:"total"`
	Page         int                  `json:"page"`
	PerPage      int                  `json:"per_page"`
	CalculatedAt *time.Time           `json:"calculated_at"`
}

type SegmentYearlyResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         SegmentYearlyPage
}
