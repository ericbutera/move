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

	value, err := service.retainCrop(ctx, owner, request)
	if err != nil {
		return segment.SavedSegment{}, err
	}

	source := request.Source()
	value.Builder = &source

	return service.saveDefinition(ctx, owner, value)
}
