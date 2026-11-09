package models

import (
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type AdminSegmentExportRequest struct {
	AdminRecordRequest

	After uuid.UUID `query:"after"`
}
type AdminSegmentExportResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         segment.Collection
}
type AdminSegmentImportRequest struct {
	AdminRecordRequest

	Body segment.TransferEntry
}
type AdminSegmentImportResult struct {
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status" enum:"imported,skipped"`
}
type AdminSegmentImportResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         AdminSegmentImportResult
}

type AdminSegmentRegenerateRequest struct {
	AdminRecordRequest

	Body struct {
		IDs []uuid.UUID `json:"ids" minItems:"1" maxItems:"1000"`
	}
}

type AdminSegmentRegenerateResult struct {
	Task         WorkflowReference `json:"task"`
	SegmentCount int               `json:"segment_count"`
}

type AdminSegmentRegenerateResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         AdminSegmentRegenerateResult
}
