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

	if saved.CanManage != nil && !*saved.CanManage {
		return segment.SavedSegment{}, segment.ErrNotFound
	}

	reference := saved.Reference(owner)
	reference.Rematch = true

	return service.enqueueRebuild(ctx, saved, reference)
}

func (service *Segments) enqueueRebuild(ctx context.Context, saved segment.SavedSegment,
	reference segment.Reference,
) (segment.SavedSegment, error) {
	if err := service.scheduler.RebuildSegments(ctx, reference); err != nil {
		return segment.SavedSegment{}, err
	}
	// Only the workflow writes status. An enqueue response cannot overwrite a completed run.
	return saved, nil
}
