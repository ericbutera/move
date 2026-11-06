package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

func (service *Segments) EditBuilder(_ context.Context, _ uuid.UUID, _ models.SegmentRequest) (models.SegmentBuilder, error) {
	return models.SegmentBuilder{}, segment.ErrImmutable
}

func (service *Segments) ReplaceRoute(_ context.Context, _ uuid.UUID, _ models.ReplaceSegmentRouteRequest) (segment.SavedSegment, error) {
	return segment.SavedSegment{}, segment.ErrImmutable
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
