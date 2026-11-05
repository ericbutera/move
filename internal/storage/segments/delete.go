package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	row "github.com/ericbutera/move/internal/storage/ent/segment"
	"github.com/ericbutera/move/internal/storage/segmentstate"
	"github.com/google/uuid"
)

// Delete clears only activity summaries that depended on the definition’s efforts.
func (repository *Repository) Delete(ctx context.Context, reference segment.Reference) error {
	if reference.ID == uuid.Nil || reference.UserID == uuid.Nil || reference.CreatedAt.IsZero() {
		return segment.ErrInvalidReference
	}

	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := deleteDefinition(ctx, tx.Client(), reference); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func deleteDefinition(ctx context.Context, client *ent.Client, reference segment.Reference) error {
	if err := segmentstate.LockDefinitionChanges(ctx, client, reference.UserID); err != nil {
		return err
	}

	saved, err := client.Segment.Query().Where(row.IDEQ(reference.ID)).
		Select(row.FieldID, row.FieldUserPid, row.FieldCreatedAt, row.FieldSha256).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return nil
	}

	if err != nil {
		return err
	}

	if saved.UserPid != reference.UserID {
		return segment.ErrNotFound
	}

	if !saved.CreatedAt.Equal(reference.CreatedAt) || saved.Sha256 != reference.SHA256 {
		return nil
	}

	ids, err := affectedActivities(ctx, client, reference.UserID, reference.ID)
	if err != nil {
		return err
	}

	// Remove efforts/awards before their activity summaries, matching source invalidation order.
	if err := client.Segment.DeleteOneID(reference.ID).Exec(ctx); err != nil {
		return err
	}

	if _, err := client.ExecContext(ctx,
		"DELETE FROM activity_achievements WHERE activity_id=ANY($1) AND user_pid=$2", ids, reference.UserID); err != nil {
		return err
	}

	return segmentstate.InvalidateOwner(ctx, client, reference.UserID)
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
