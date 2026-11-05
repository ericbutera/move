package segments

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/google/uuid"
)

func (repository *Repository) definitions(ctx context.Context, owner, after uuid.UUID) ([]segment.Definition, error) {
	rows, err := repository.client.Segment.Query().Where(row.UserPidEQ(owner), row.IDGT(after)).
		Order(row.ByID()).Limit(25).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]segment.Definition, 0, len(rows))
	for _, saved := range rows {
		points, err := ReadPoints(ctx, repository.client, saved.ID)
		if err != nil {
			return nil, err
		}

		result = append(result, segment.Definition{SavedSegment: summary(saved), Points: points})
	}

	return result, nil
}
