package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
)

// FindPage reads a bounded window of saved summaries.
func (repository *Repository) FindPage(ctx context.Context, owner uuid.UUID, request models.ActivityListRequest,
) ([]activity.Saved, error) {
	selection := listQuery{owner: owner, request: request}

	rows, err := selection.query(repository.client).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]activity.Saved, 0, len(rows))
	references := make([]activity.Reference, 0, len(rows))

	for _, row := range rows {
		result = append(result, saved(row))
		references = append(references, selectedReference(row))
	}

	if err := repository.addRouteAvailability(ctx, result); err != nil {
		return nil, err
	}

	if err := repository.addLoads(ctx, result, references); err != nil {
		return nil, err
	}

	err = repository.addHighlights(ctx, result, references)

	return result, err
}
