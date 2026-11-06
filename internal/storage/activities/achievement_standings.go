package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/segmentaward"
	"github.com/google/uuid"
)

func readAchievementSelections(ctx context.Context, client *ent.Client, references []activity.Reference,
) (map[uuid.UUID]activity.AchievementSelection, error) {
	ids := make([]uuid.UUID, 0, len(references))
	selected := make(map[uuid.UUID]uuid.UUID, len(references))

	for _, reference := range references {
		ids = append(ids, reference.ID)
		selected[reference.ID] = reference.RecordingID
	}

	// Read this page's immutable earned awards, independent of current standings.
	rows, err := client.SegmentAward.Query().Where(segmentaward.UserPidEQ(references[0].UserID),
		segmentaward.ActivityIDIn(ids...)).
		Select(segmentaward.FieldID, segmentaward.FieldActivityID, segmentaward.FieldRecordingID,
			segmentaward.FieldSegmentID, segmentaward.FieldPersonalRank).
		Order(segmentaward.ByActivityID(), segmentaward.ByStartedAt(), segmentaward.ByStartedAtNs(), segmentaward.ByID()).
		ForShare().All(ctx)
	if err != nil {
		return nil, err
	}

	result, err := readOverallAchievementSelections(ctx, client, references)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		if selected[row.ActivityID] == row.RecordingID {
			selection := result[row.ActivityID]
			selection.Add(activity.AchievementHighlight{EffortID: row.ID, SegmentID: row.SegmentID, PersonalRank: row.PersonalRank})
			result[row.ActivityID] = selection
		}
	}

	return result, nil
}
