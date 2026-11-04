package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/google/uuid"
)

// Delete clears only activity summaries that depended on the definition’s efforts.
func (repository *Repository) Delete(ctx context.Context, owner, id uuid.UUID) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := deleteDefinition(ctx, tx.Client(), owner, id); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func deleteDefinition(ctx context.Context, client *ent.Client, owner, id uuid.UUID) error {
	_, err := client.Segment.Query().Where(row.IDEQ(id), row.UserPidEQ(owner)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return segment.ErrNotFound
	}

	if err != nil {
		return err
	}

	ids, err := affectedActivities(ctx, client, owner, id)
	if err != nil {
		return err
	}

	// Remove efforts/awards before their activity summaries, matching source invalidation order.
	if err := client.Segment.DeleteOneID(id).Exec(ctx); err != nil {
		return err
	}

	_, err = client.ExecContext(ctx,
		"DELETE FROM activity_achievements WHERE activity_id=ANY($1) AND user_pid=$2", ids, owner)

	return err
}

func affectedActivities(ctx context.Context, client *ent.Client, owner, id uuid.UUID,
) (ids []uuid.UUID, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT DISTINCT activity_id FROM segment_efforts
 WHERE segment_id=$1 AND user_pid=$2 ORDER BY activity_id`, id, owner)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	ids = []uuid.UUID{}

	for rows.Next() {
		var activityID uuid.UUID
		if err := rows.Scan(&activityID); err != nil {
			return nil, err
		}

		ids = append(ids, activityID)
	}

	return ids, rows.Err()
}
