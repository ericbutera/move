package fitness

import (
	"context"
	"errors"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/fitness"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	loadrow "github.com/ericbutera/move/internal/storage/ent/activityload"
	"github.com/ericbutera/move/internal/storage/recordings"
)

// SaveLoad estimates one exact current selection under its activity lock.
func (repository *Repository) SaveLoad(ctx context.Context, reference activity.Reference) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := saveLoad(ctx, tx.Client(), reference); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func saveLoad(ctx context.Context, client *ent.Client, reference activity.Reference) error {
	row, err := client.Activity.Query().Where(
		activityrow.IDEQ(reference.ID), activityrow.UserPidEQ(reference.UserID),
		activityrow.RecordingIDEQ(reference.RecordingID), activityrow.RecordingSha256EQ(reference.SHA256),
		activityrow.DeletedAtIsNil()).WithRecording().ForUpdate().Only(ctx)

	if ent.IsNotFound(err) {
		return nil
	}

	if err != nil {
		return err
	}

	summary := recordings.Summary(row.Edges.Recording)
	summary.Sport = row.Sport
	saved := activity.Saved{ID: row.ID, Summary: summary}
	load := fitness.Estimate(saved)

	if row.Edges.Recording.SessionCount > 1 && row.Sport == row.Edges.Recording.Sport {
		sessions, err := recordings.SessionPage(ctx, client, reference.RecordingID, 0, activity.MaxSessions)
		if err != nil {
			return err
		}

		load = fitness.EstimateSessions(saved, sessions)
	}

	same, err := loadMatches(ctx, client, reference, load)

	if err != nil || same {
		return err
	}

	if err := InvalidateActivity(ctx, client, reference.UserID, reference.ID); err != nil {
		return err
	}

	if load == nil {
		return nil
	}

	return client.ActivityLoad.Create().SetID(reference.ID).SetUserPid(reference.UserID).
		SetRecordingID(reference.RecordingID).SetRecordingSha256(reference.SHA256).
		SetDay(load.Day).SetTrainingLoad(load.Value).SetMethod(load.Method).
		OnConflict(sql.ConflictColumns(loadrow.FieldID)).UpdateNewValues().Exec(ctx)
}
