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
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/ericbutera/move/internal/storage/recordings"
)

// SaveLoad holds the recording before its selected activity, like other analysis writers.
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
	row, err := loadSelection(ctx, client, reference)

	if ent.IsNotFound(err) {
		return nil
	}

	if err != nil {
		return err
	}

	summary := recordings.Summary(row.Edges.Recording)
	summary.Sport = row.Sport
	saved := activity.Saved{ID: row.ID, Summary: summary}

	zones, err := savedLoadZones(ctx, client, reference, summary.StartedAt)
	if err != nil {
		return err
	}

	load := fitness.EstimateWithZones(saved, zones[activity.WholeRecordingZones])

	if row.Edges.Recording.SessionCount > 1 && row.Sport == row.Edges.Recording.Sport {
		sessions, err := recordings.SessionPage(ctx, client, reference.RecordingID, 0, activity.MaxSessions)
		if err != nil {
			return err
		}

		load = fitness.EstimateSessionZones(saved, sessions, zones)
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

// The load insert takes a recording foreign-key lock. Acquire it before the selection
// lock so concurrent recording-first analysis cannot form a lock cycle.
func loadSelection(ctx context.Context, client *ent.Client, reference activity.Reference) (*ent.Activity, error) {
	_, err := client.Recording.Query().Where(recordingrow.IDEQ(reference.RecordingID),
		recordingrow.UserPidEQ(reference.UserID), recordingrow.Sha256EQ(reference.SHA256),
		recordingrow.StageEQ(activity.RecordingComplete)).ForUpdate(recordings.OutputLock).
		Select(recordingrow.FieldID).Only(ctx)
	if err != nil {
		return nil, err
	}

	return client.Activity.Query().Where(
		activityrow.IDEQ(reference.ID), activityrow.UserPidEQ(reference.UserID),
		activityrow.RecordingIDEQ(reference.RecordingID), activityrow.RecordingSha256EQ(reference.SHA256),
		activityrow.DeletedAtIsNil()).WithRecording().ForUpdate().Only(ctx)
}
