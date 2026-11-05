package activities

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	"github.com/google/uuid"
)

func (repository *Repository) Update(ctx context.Context, owner uuid.UUID,
	request models.UpdateActivityRequest,
) (models.ActivityDetails, error) {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return models.ActivityDetails{}, err
	}

	selected, err := tx.Activity.Query().Where(activityrow.IDEQ(request.ID),
		activityrow.UserPidEQ(owner), activityrow.DeletedAtIsNil()).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		err = activity.ErrNotFound
	}

	if err != nil {
		return models.ActivityDetails{}, errors.Join(err, tx.Rollback())
	}

	if err := updateActivity(ctx, tx.Client(), owner, request); err != nil {
		return models.ActivityDetails{}, errors.Join(err, tx.Rollback())
	}

	if request.Body.Sport != nil {
		if err := invalidateOutputs(ctx, tx.Client(), request.ID, owner, selected.RecordingID); err != nil {
			return models.ActivityDetails{}, errors.Join(err, tx.Rollback())
		}

		if err := heatmaps.InitializeContribution(ctx, tx.Client(), selectedReference(selected)); err != nil {
			return models.ActivityDetails{}, errors.Join(err, tx.Rollback())
		}
	}

	if err := tx.Commit(); err != nil {
		return models.ActivityDetails{}, err
	}

	return repository.Detail(ctx, owner, request.ID)
}

func updateActivity(ctx context.Context,
	client *ent.Client, owner uuid.UUID, request models.UpdateActivityRequest,
) error {
	patch := request.Body

	update := client.Activity.Update().Where(
		activityrow.IDEQ(request.ID), activityrow.UserPidEQ(owner), activityrow.DeletedAtIsNil(),
	).SetNillableEditedTitle(patch.Title).SetNillableActivityType(patch.ActivityType).
		SetNillableDescription(patch.Description).SetNillablePrivateNotes(patch.PrivateNotes).
		SetNillableGearName(patch.GearName)
	if patch.Sport != nil {
		sport := activity.Sport(*patch.Sport)
		update.SetSport(sport).SetEditedSport(sport).ClearClimbsError().ClearHeartRateZonesError()
	}

	if patch.LocationName != nil {
		if *patch.LocationName == "" {
			update.ClearEditedLocationName()
		} else {
			update.SetEditedLocationName(*patch.LocationName)
		}
	}

	count, err := update.Save(ctx)
	if err != nil {
		return err
	}

	if count == 0 {
		return activity.ErrNotFound
	}

	return nil
}

// Delete retains the original and tombstone so late ingestion cannot revive a removed activity.
func (repository *Repository) Delete(ctx context.Context, owner, id uuid.UUID) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := deleteActivity(ctx, tx.Client(), owner, id); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func deleteActivity(ctx context.Context, client *ent.Client, owner, id uuid.UUID) error {
	selected, err := client.Activity.Query().Where(activityrow.IDEQ(id),
		activityrow.UserPidEQ(owner)).ForUpdate().Only(ctx)
	if ent.IsNotFound(err) {
		return activity.ErrNotFound
	}

	if err != nil {
		return err
	}

	if selected.DeletedAt != nil {
		return nil
	}

	if err := invalidateOutputs(ctx, client, id, owner, selected.RecordingID); err != nil {
		return err
	}

	count, err := client.Activity.Update().Where(activityrow.IDEQ(id), activityrow.UserPidEQ(owner),
		activityrow.DeletedAtIsNil()).SetDeletedAt(time.Now().UTC()).Save(ctx)
	if err != nil {
		return err
	}

	if count == 0 {
		return activity.ErrNotFound
	}

	_, err = client.ExecContext(ctx, `UPDATE activity_uploads SET activity_id=NULL
WHERE activity_id=$1 AND user_pid=$2`, id, owner)

	return err
}
