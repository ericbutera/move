package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/google/uuid"
)

func lockSelectedReferences(ctx context.Context, client *ent.Client,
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
	hashes, err := lockSelectedRecordings(ctx, client, references[0].UserID, recordings)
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

func lockSelectedRecordings(ctx context.Context, client *ent.Client, owner uuid.UUID,
	ids []uuid.UUID,
) (map[uuid.UUID]string, error) {
	rows, err := client.Recording.Query().Where(recordingrow.IDIn(ids...), recordingrow.UserPidEQ(owner),
		recordingrow.StageEQ(activity.RecordingComplete)).
		Order(recordingrow.ByID()).ForUpdate(recordings.OutputLock).
		Select(recordingrow.FieldID, recordingrow.FieldSha256).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make(map[uuid.UUID]string, len(rows))

	for _, row := range rows {
		result[row.ID] = row.Sha256
	}

	return result, nil
}
