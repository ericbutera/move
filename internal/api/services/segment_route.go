package services

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

func (service *Segments) EditBuilder(ctx context.Context, owner uuid.UUID, request models.SegmentRequest) (models.SegmentBuilder, error) {
	return service.repository.EditBuilder(ctx, owner, request)
}

func (service *Segments) ReplaceRoute(ctx context.Context, owner uuid.UUID, request models.ReplaceSegmentRouteRequest) (segment.SavedSegment, error) {
	saved, err := service.repository.Get(ctx, owner, request.ID)
	if err != nil {
		return saved, err
	}

	if saved.SourceSHA256 != request.Body.SHA256 {
		return saved, segment.ErrBuilderChanged
	}

	origin, err := service.repository.BuilderOrigin(ctx, owner, request.ID)
	if err != nil {
		return saved, err
	}

	crop, err := (models.CreateSegmentFromActivityRequest{ID: origin.ActivityID, Body: request.Body.Crop}).Prepare()
	if err != nil {
		return saved, err
	}

	if crop.Body.RecordingID != origin.RecordingID || crop.Body.SHA256 != origin.SHA256 || crop.Body.PartNo != origin.PartNo {
		return saved, segment.ErrBuilderChanged
	}

	value, err := service.retainCrop(ctx, owner, crop)
	if err != nil {
		return saved, err
	}

	if value.SHA256 == saved.SourceSHA256 {
		return saved, nil
	}

	reference := saved.Reference(owner)

	reference.Replacement = &segment.Replacement{Original: activity.ObjectReference{URI: value.SourceURI, SHA256: value.SHA256}, Source: crop.Source()}
	if err := service.scheduler.RebuildSegments(ctx, reference); err != nil {
		return saved, err
	}

	saved.ProcessingStatus = segment.ProcessingPending

	return saved, nil
}

func (service *Segments) retainCrop(ctx context.Context, owner uuid.UUID, request models.CreateSegmentFromActivityRequest) (segment.Definition, error) {
	points, err := service.repository.Crop(ctx, owner, request)
	if err != nil {
		return segment.Definition{}, err
	}

	data, err := segment.BuilderGPX(request.Body.Title, request.Source(), points)
	if err != nil {
		return segment.Definition{}, err
	}

	return service.retainDefinition(ctx, owner, models.SegmentUploadRequest{Filename: "activity-segment.gpx", RawBody: data})
}
