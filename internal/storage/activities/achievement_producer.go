package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/google/uuid"
)

// CreateAchievementSummaries publishes only current source selections, one small
// page at a time. Callers pass the existing selected-history references.
func (repository *Repository) CreateAchievementSummaries(ctx context.Context, references []activity.Reference) error {
	if len(references) == 0 {
		return nil
	}

	if len(references) > 25 {
		return activity.ErrInvalidReference
	}

	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := publishAchievements(ctx, tx.Client(), references); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func publishAchievements(ctx context.Context, client *ent.Client, references []activity.Reference) error {
	current, err := lockAchievementSelections(ctx, client, references)
	if err != nil || len(current) == 0 {
		return err
	}

	selections, err := readAchievementSelections(ctx, client, current)
	if err != nil {
		return err
	}

	if err := writeAchievementSummaries(ctx, client, current, selections); err != nil {
		return err
	}

	return replaceAchievementHighlights(ctx, client, current, selections)
}

func lockAchievementSelections(ctx context.Context, client *ent.Client,
	references []activity.Reference,
) ([]activity.Reference, error) {
	ids, recordings := make([]uuid.UUID, 0, len(references)), make([]uuid.UUID, 0, len(references))
	expected := make(map[uuid.UUID]activity.Reference, len(references))

	for _, reference := range references {
		if reference.UserID != references[0].UserID {
			return nil, activity.ErrInvalidReference
		}

		ids, recordings = append(ids, reference.ID), append(recordings, reference.RecordingID)
		expected[reference.ID] = reference
	}

	// Match the other producers' recording-before-selection lock order.
	hashes, err := lockAchievementRecordings(ctx, client, references[0].UserID, recordings)
	if err != nil {
		return nil, err
	}

	rows, err := client.Activity.Query().Where(activityrow.IDIn(ids...),
		activityrow.UserPidEQ(references[0].UserID), activityrow.DeletedAtIsNil()).
		Order(activityrow.ByID()).ForShare().All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]activity.Reference, 0, len(rows))

	for _, row := range rows {
		reference := selectedReference(row)
		if reference == expected[row.ID] && hashes[reference.RecordingID] == reference.SHA256 {
			result = append(result, reference)
		}
	}

	return result, nil
}

func lockAchievementRecordings(ctx context.Context, client *ent.Client, owner uuid.UUID,
	ids []uuid.UUID,
) (map[uuid.UUID]string, error) {
	rows, err := client.Recording.Query().Where(recordingrow.IDIn(ids...), recordingrow.UserPidEQ(owner),
		recordingrow.StageEQ(activity.RecordingComplete)).
		Order(recordingrow.ByID()).ForUpdate().Select(recordingrow.FieldID, recordingrow.FieldSha256).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID]string, len(rows))

	for _, row := range rows {
		result[row.ID] = row.Sha256
	}

	return result, nil
}
