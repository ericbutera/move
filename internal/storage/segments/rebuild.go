package segments

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/activities"
	"github.com/google/uuid"
)

func (repository *Repository) ActivityPage(ctx context.Context, owner, after uuid.UUID) ([]activity.Reference, error) {
	return activities.NewRepository(repository.client).SelectedPage(ctx, owner, after)
}
