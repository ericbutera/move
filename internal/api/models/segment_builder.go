package models

import (
	"encoding/hex"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

type SegmentBuilderRequest struct {
	ID   uuid.UUID `path:"id"`
	Page int       `query:"page" default:"1" minimum:"1"`
}
type SegmentBuilder struct {
	Edit        *SegmentBuilderEdit    `json:"edit,omitempty"`
	ActivityID  uuid.UUID              `json:"activity_id"`
	RecordingID uuid.UUID              `json:"recording_id"`
	SHA256      string                 `json:"recording_sha256"`
	Title       string                 `json:"title"`
	Status      string                 `json:"status"           enum:"ready,empty,pending,unavailable"`
	Page        int                    `json:"page"`
	TotalParts  int                    `json:"total_parts"`
	PartNo      int                    `json:"part_no"`
	PointCount  int                    `json:"point_count"`
	Points      []segment.BuilderPoint `json:"points"           nullable:"false"`
}
type SegmentBuilderResponse struct {
	CacheControl string `header:"Cache-Control"`
	Body         SegmentBuilder
}
type SegmentCrop struct {
	RecordingID uuid.UUID `json:"recording_id"`
	SHA256      string    `json:"recording_sha256" minLength:"64" maxLength:"64"`
	Title       string    `json:"title"            minLength:"1"  maxLength:"255"`
	PartNo      int       `json:"part_no"          minimum:"0"`
	FirstSample int       `json:"first_sample"     minimum:"0"`
	LastSample  int       `json:"last_sample"      minimum:"1"`
}
type CreateSegmentFromActivityRequest struct {
	ID   uuid.UUID `path:"id"`
	Body SegmentCrop
}

func (request CreateSegmentFromActivityRequest) Prepare() (CreateSegmentFromActivityRequest, error) {
	value, err := (UpdateSegmentRequest{Body: SegmentPatch{Title: &request.Body.Title}}).Prepare()
	if err != nil {
		return request, err
	}

	request.Body.Title = *value.Body.Title

	hash, err := hex.DecodeString(request.Body.SHA256)
	if err != nil || len(hash) != 32 || request.Body.RecordingID == uuid.Nil || request.Body.PartNo < 0 || request.Body.FirstSample < 0 || request.Body.LastSample <= request.Body.FirstSample {
		return request, segment.ErrInvalid
	}

	return request, nil
}

func (request CreateSegmentFromActivityRequest) Source() segment.BuilderSource {
	return segment.BuilderSource{ActivityID: request.ID, RecordingID: request.Body.RecordingID, SHA256: request.Body.SHA256, PartNo: request.Body.PartNo, FirstSample: request.Body.FirstSample, LastSample: request.Body.LastSample}
}

type SegmentBuilderEdit struct {
	ID          uuid.UUID `json:"id"`
	SHA256      string    `json:"sha256"`
	Title       string    `json:"title"`
	FirstSample int       `json:"first_sample"`
	LastSample  int       `json:"last_sample"`
}
type SegmentRouteChange struct {
	SHA256 string      `json:"segment_sha256" minLength:"64" maxLength:"64"`
	Crop   SegmentCrop `json:"crop"`
}
type ReplaceSegmentRouteRequest struct {
	ID   uuid.UUID `path:"id"`
	Body SegmentRouteChange
}
