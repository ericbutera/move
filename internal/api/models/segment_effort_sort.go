package models

import (
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/segment"
)

// SegmentEffortSort supplies one vocabulary to HTTP schemas and internal callers.
type SegmentEffortSort string

const (
	SegmentSortRecent  SegmentEffortSort = "recent"
	SegmentSortFastest SegmentEffortSort = "fastest"
	SegmentSortAwards  SegmentEffortSort = "awards"
	SegmentSortOverall SegmentEffortSort = "overall"
)

func segmentEffortSorts() []SegmentEffortSort {
	return []SegmentEffortSort{SegmentSortRecent, SegmentSortFastest, SegmentSortAwards, SegmentSortOverall}
}

func (SegmentEffortSort) Schema(huma.Registry) *huma.Schema {
	supported := segmentEffortSorts()
	values := make([]any, 0, len(supported))

	for _, sort := range supported {
		values = append(values, string(sort))
	}

	return &huma.Schema{Type: huma.TypeString, Enum: values}
}

func (sort SegmentEffortSort) Validate() error {
	if !slices.Contains(segmentEffortSorts(), sort) {
		return segment.ErrInvalid
	}

	return nil
}
