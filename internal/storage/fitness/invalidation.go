package fitness

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/fitness"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	loadrow "github.com/ericbutera/move/internal/storage/ent/activityload"
	"github.com/google/uuid"
)

// InvalidateActivity removes the old fact and dirties history inside the source mutation's transaction.
func InvalidateActivity(ctx context.Context, client *ent.Client, owner, id uuid.UUID) error {
	day, err := earliestActivityDay(ctx, client.Activity.Query().Where(
		activityrow.IDEQ(id), activityrow.UserPidEQ(owner)))
	if err != nil {
		return err
	}

	old, err := client.ActivityLoad.Query().Where(loadrow.IDEQ(id), loadrow.UserPidEQ(owner)).Only(ctx)

	if err != nil && !ent.IsNotFound(err) {
		return err
	}

	if old != nil && old.Day.Before(day) {
		day = old.Day
	}

	if err := markDirty(ctx, client, owner, day); err != nil {
		return err
	}

	_, err = client.ActivityLoad.Delete().Where(loadrow.IDEQ(id), loadrow.UserPidEQ(owner)).Exec(ctx)

	return err
}

// InvalidateOwner makes an explicit full recalculation visible before it is enqueued.
func (repository *Repository) InvalidateOwner(ctx context.Context, owner uuid.UUID) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	day, err := earliestActivityDay(ctx, tx.Client().Activity.Query().Where(
		activityrow.UserPidEQ(owner), activityrow.DeletedAtIsNil()))
	if err == nil {
		err = markDirty(ctx, tx.Client(), owner, day)
	}

	if err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func earliestActivityDay(ctx context.Context, query *ent.ActivityQuery) (time.Time, error) {
	row, err := query.Where(activityrow.StartedAtNotNil()).Order(ent.Asc(activityrow.FieldStartedAt)).First(ctx)

	if ent.IsNotFound(err) {
		return fitness.UTCDate(time.Now()), nil
	}

	if err != nil {
		return time.Time{}, err
	}

	return fitness.UTCDate(*row.StartedAt), nil
}
