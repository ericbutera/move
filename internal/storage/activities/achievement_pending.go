package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/activityachievement"
	"github.com/google/uuid"
)

// References have already been validated and share-locked by lockSelectedReferences.
func unpublishedAchievements(ctx context.Context, client *ent.Client, references []activity.Reference) ([]activity.Reference, error) {
	ids := make([]uuid.UUID, 0, len(references))

	for _, reference := range references {
		ids = append(ids, reference.ID)
	}

	rows, err := client.ActivityAchievement.Query().Where(activityachievement.IDIn(ids...),
		activityachievement.UserPidEQ(references[0].UserID)).
		Select(activityachievement.FieldID, activityachievement.FieldRecordingID, activityachievement.FieldRecordingSha256).All(ctx)
	if err != nil {
		return nil, err
	}

	published := make(map[uuid.UUID]*ent.ActivityAchievement, len(rows))

	for _, row := range rows {
		published[row.ID] = row
	}

	result := make([]activity.Reference, 0, len(references))

	for _, reference := range references {
		saved := published[reference.ID]
		if saved == nil || saved.RecordingID != reference.RecordingID || saved.RecordingSha256 != reference.SHA256 {
			result = append(result, reference)
		}
	}

	return result, nil
}
