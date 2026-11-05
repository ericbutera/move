package services

import (
	"context"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

func (service *Segments) Builder(ctx context.Context, owner uuid.UUID, request models.SegmentBuilderRequest) (models.SegmentBuilder, error) {
	return service.repository.Builder(ctx, owner, request)
}

func (service *Segments) CreateFromActivity(ctx context.Context, owner uuid.UUID, request models.CreateSegmentFromActivityRequest) (segment.SavedSegment, error) {
	request, err := request.Prepare()
	if err != nil {
		return segment.SavedSegment{}, err
	}
	points, err := service.repository.Crop(ctx, owner, request)
	if err != nil {
		return segment.SavedSegment{}, err
	}
	source := request.Source()
	data, err := segment.BuilderGPX(request.Body.Title, source, points)
	if err != nil {
		return segment.SavedSegment{}, err
	}
	return service.upload(ctx, owner, models.SegmentUploadRequest{Filename: "activity-segment.gpx", RawBody: data}, &source)
}
