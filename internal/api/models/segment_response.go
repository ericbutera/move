package models

import (
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/ericbutera/move/internal/segment"
)

type SegmentResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         segment.SavedSegment
}

type SegmentDeleteResponse struct {
	CacheControl string `header:"Cache-Control"`
}

type SegmentPage struct {
	Segments   []segment.SavedSegment `json:"segments"    nullable:"false"`
	NextCursor *string                `json:"next_cursor"`
}

type SegmentListResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         SegmentPage
}

func NewSegmentPage(request SegmentListRequest, rows []segment.SavedSegment) (SegmentPage, error) {
	visible, next := pagination.Window(rows, request.Limit)

	page := SegmentPage{Segments: visible}
	if next == nil {
		return page, nil
	}

	cursor, err := pagination.EncodeCursor(SegmentPosition{
		ID: next.ID, CreatedAt: next.CreatedAt, Filter: request.FilterHash(),
	})
	if err != nil {
		return SegmentPage{}, err
	}

	page.NextCursor = &cursor

	return page, nil
}
