package activities

import (
	"context"

	"github.com/ericbutera/move/internal/core/observability"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
)

// ActivityCounts reads current inventory; workflow counters describe attempts.
func (repository *Repository) ActivityCounts(ctx context.Context) ([]observability.ActivityCount, error) {
	var rows []observability.ActivityCount

	err := repository.client.Activity.Query().Where(activityrow.DeletedAtIsNil()).
		GroupBy(activityrow.FieldSource).Aggregate(ent.Count()).Scan(ctx, &rows)

	return rows, err
}
