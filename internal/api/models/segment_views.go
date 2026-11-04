package models

import (
	"strings"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

// SegmentEffortsRequest binds page and date filters to one authorized definition.
type SegmentEffortsRequest struct {
	ID   uuid.UUID `path:"id"`
	Page int       `query:"page" default:"1"                  minimum:"1"      maximum:"10000"`
	Sort string    `query:"sort" enum:"recent,fastest,awards" default:"recent"`
	From string    `query:"from" format:"date-time"           maxLength:"35"`
	To   string    `query:"to"   format:"date-time"           maxLength:"35"`
}

func (request SegmentEffortsRequest) Prepare() (SegmentEffortsRequest, error) {
	if request.Page == 0 {
		request.Page = 1
	}

	if request.Sort == "" {
		request.Sort = "recent"
	}

	if request.Page < 1 || request.Page > 10000 ||
		(request.Sort != "recent" && request.Sort != "fastest" && request.Sort != "awards") ||
		ValidateDateRange(request.From, request.To) != nil {
		return request, segment.ErrInvalid
	}

	return request, nil
}

type SegmentEffortPage struct {
	Efforts []segment.Attempt `json:"efforts"  nullable:"false"`
	Total   int               `json:"total"`
	Page    int               `json:"page"`
	PerPage int               `json:"per_page"`
}

type SegmentEffortsResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         SegmentEffortPage
}

type SegmentComparisonRequest struct {
	ID      uuid.UUID `path:"id"`
	Efforts string    `query:"efforts" maxLength:"295"`
}

func (request SegmentComparisonRequest) IDs() ([]uuid.UUID, error) {
	values := strings.Split(request.Efforts, ",")
	if len(values) > 8 || request.Efforts == "" {
		return nil, segment.ErrInvalid
	}

	result := make([]uuid.UUID, 0, len(values))

	seen := make(map[uuid.UUID]bool, len(values))
	for _, value := range values {
		id, err := uuid.Parse(value)
		if err != nil || seen[id] {
			return nil, segment.ErrInvalid
		}

		seen[id] = true
		result = append(result, id)
	}

	return result, nil
}

type SegmentComparison struct {
	Efforts []segment.Attempt `json:"efforts" nullable:"false"`
}

type SegmentComparisonResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         SegmentComparison
}

type SegmentRouteResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         []segment.Point
}
