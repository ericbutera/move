package segmentviews

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/google/uuid"
)

func (repository *Repository) Route(ctx context.Context, owner, id uuid.UUID) ([]segment.Point, error) {
	if err := repository.authorize(ctx, owner, id); err != nil {
		return nil, err
	}

	return segments.ReadPoints(ctx, repository.client, id)
}
