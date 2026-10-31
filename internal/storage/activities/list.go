package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/google/uuid"
)

func (repository *Repository) List(
	ctx context.Context, ownerID uuid.UUID, input activities.ActivityQuery,
) ([]activities.Activity, error) {
	query := repository.client.Activity.Query().Where(activity.OwnerPidEQ(ownerID))
	if input.Filters.ActivityType != "" {
		query.Where(activity.ActivityTypeEQ(string(input.Filters.ActivityType)))
	}

	if cursor := input.After; cursor != nil {
		query.Where(activity.Or(
			activity.StartAtLT(cursor.Start), activity.And(activity.StartAtEQ(cursor.Start), activity.IDLT(cursor.ID)),
		))
	}

	rows, err := query.Order(ent.Desc(activity.FieldStartAt), ent.Desc(activity.FieldID)).Limit(input.Limit()).All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]activities.Activity, 0, len(rows))
	for _, row := range rows {
		out = append(out, activities.Activity{
			ID: row.ID, Title: row.Title, Start: row.StartAt.UTC(),
			Location: row.Location, Type: activitytypes.Type(row.ActivityType),
		})
	}

	return out, nil
}
