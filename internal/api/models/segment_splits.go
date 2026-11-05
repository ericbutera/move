package models

import (
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type SplitStatus string

const (
	SplitPending     SplitStatus = "pending"
	SplitReady       SplitStatus = "ready"
	SplitEmpty       SplitStatus = "empty"
	SplitUnavailable SplitStatus = "unavailable"
)

type SegmentSplitsRequest struct {
	ID       uuid.UUID `path:"id"`
	Count    int       `query:"split_count" default:"10" enum:"5,10,20"`
	EffortID uuid.UUID `query:"effort_id"`
}

func (request SegmentSplitsRequest) Prepare() (SegmentSplitsRequest, error) {
	if request.Count == 0 {
		request.Count = segment.DefaultSplitCount
	}

	if !segment.ValidSplitCount(request.Count) {
		return request, segment.ErrInvalid
	}

	return request, nil
}

type SplitResult struct {
	EffortID     uuid.UUID `json:"effort_id"`
	ActivityID   uuid.UUID `json:"activity_id"`
	Title        string    `json:"title"`
	Seconds      float64   `json:"seconds"`
	AverageSpeed float64   `json:"average_speed_mps"`
}

type SegmentSplitSection struct {
	Number           int           `json:"number"`
	Best             *SplitResult  `json:"best"`
	Top              []SplitResult `json:"top"                nullable:"false"`
	SelectedSeconds  *float64      `json:"selected_seconds"`
	AvailableSeconds *float64      `json:"available_seconds"`
	SelectedSpeed    *float64      `json:"selected_speed_mps"`
}

type SegmentSplits struct {
	SplitCount         int                   `json:"split_count"`
	Status             SplitStatus           `json:"status"              enum:"pending,ready,empty,unavailable"`
	SelectedStatus     SplitStatus           `json:"selected_status"     enum:"pending,ready,empty,unavailable"`
	EffortCount        int                   `json:"effort_count"`
	TheoreticalSeconds *float64              `json:"theoretical_seconds"`
	Selected           *segment.SplitEffort  `json:"selected"`
	Sections           []SegmentSplitSection `json:"sections"            nullable:"false"`
	CalculatedAt       *time.Time            `json:"calculated_at"`
}

type SegmentSplitsResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         SegmentSplits
}

// TransformSchema preserves the null selection returned before an effort is available.
func (*SegmentSplits) TransformSchema(_ huma.Registry, schema *huma.Schema) *huma.Schema {
	schema.Properties["selected"] = &huma.Schema{AnyOf: []*huma.Schema{
		schema.Properties["selected"], {Type: huma.TypeNull},
	}}

	return schema
}
