package segments

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	segmentrow "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/google/uuid"
)

// Rebuild one saved input once, sharing the projection between personal and global facts.
func (repository *Repository) definitionProjection(ctx context.Context, reference activity.Reference, id uuid.UUID) (segment.Reference, matchProjection, activity.Sport, error) {
	saved, err := repository.client.Segment.Query().Where(segmentrow.IDEQ(id)).Only(ctx)
	if ent.IsNotFound(err) {
		return segment.Reference{}, matchProjection{}, "", segment.ErrNotFound
	}

	if err != nil {
		return segment.Reference{}, matchProjection{}, "", err
	}

	points, err := ReadPoints(ctx, repository.client, id)
	if err != nil {
		return segment.Reference{}, matchProjection{}, "", err
	}

	input, err := repository.matchingInputForDefinition(ctx, reference, points)
	if err != nil {
		return segment.Reference{}, matchProjection{}, "", err
	}

	definition := segment.Definition{SavedSegment: summary(saved, reference.UserID), Points: points}

	projection, err := input.match(definition)

	return definition.Reference(saved.UserPid), projection, input.sport, err
}
