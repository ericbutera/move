package segments

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/predicate"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/google/uuid"
)

func (repository *Repository) definitions(ctx context.Context, owner, after uuid.UUID) ([]segment.Definition, error) {
	rows, err := repository.definitionRows(ctx, after, row.UserPidEQ(owner))
	if err != nil {
		return nil, err
	}

	result := make([]segment.Definition, 0, len(rows))
	for _, saved := range rows {
		points, err := ReadPoints(ctx, repository.client, saved.ID)
		if err != nil {
			return nil, err
		}

		result = append(result, segment.Definition{SavedSegment: summary(saved, owner), Points: points})
	}

	return result, nil
}

func (repository *Repository) definitionRows(ctx context.Context, after uuid.UUID, scope ...predicate.Segment) ([]*ent.Segment, error) {
	return repository.client.Segment.Query().Where(row.IDGT(after)).Where(scope...).Order(row.ByID()).Limit(25).All(ctx)
}
