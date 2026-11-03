package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// FindPage reads a bounded saved row window; the service constructs pagination metadata.
func (repository *Repository) FindPage(ctx context.Context, owner uuid.UUID, request activity.ListRequest,
) ([]activity.Saved, error) {
	selection := listQuery{owner: owner, request: request}

	rows, err := selection.query(repository.client).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]activity.Saved, 0, len(rows))
	for _, row := range rows {
		result = append(result, saved(row))
	}

	err = repository.addRouteAvailability(ctx, result)

	return result, err
}
