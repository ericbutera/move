package services

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

func (service *Segments) Rebuild(ctx context.Context, owner, id uuid.UUID) (segment.SavedSegment, error) {
	saved, err := service.repository.Get(ctx, owner, id)
	if err != nil {
		return segment.SavedSegment{}, err
	}

	return service.enqueueRebuild(ctx, owner, saved)
}

func (service *Segments) enqueueRebuild(ctx context.Context, owner uuid.UUID,
	saved segment.SavedSegment,
) (segment.SavedSegment, error) {
	if err := service.scheduler.RebuildSegments(ctx, saved.Reference(owner)); err != nil {
		return segment.SavedSegment{}, err
	}
	// Only the workflow writes status. An enqueue response cannot overwrite a completed run.
	return saved, nil
}
