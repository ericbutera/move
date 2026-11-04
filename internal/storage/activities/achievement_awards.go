package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func readAchievementSelections(ctx context.Context, client *ent.Client, references []activity.Reference,
) (result map[uuid.UUID]activity.AchievementSelection, resultErr error) {
	ids := make([]uuid.UUID, 0, len(references))
	selected := make(map[uuid.UUID]uuid.UUID, len(references))

	for _, reference := range references {
		ids = append(ids, reference.ID)
		selected[reference.ID] = reference.RecordingID
	}

	// Hold only this page's generated awards through publication. Definition
	// deletion then clears the affected summaries after removing its awards.
	rows, err := client.QueryContext(ctx, `SELECT activity_id,recording_id,effort_id,segment_id,kind
 FROM segment_awards WHERE user_pid=$1 AND activity_id=ANY($2)
 ORDER BY activity_id,started_at,started_at_ns,effort_id FOR SHARE`, references[0].UserID, ids)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = make(map[uuid.UUID]activity.AchievementSelection, len(references))

	for rows.Next() {
		var id, recordingID uuid.UUID

		var award activity.AchievementHighlight
		if err := rows.Scan(&id, &recordingID, &award.EffortID, &award.SegmentID, &award.Kind); err != nil {
			return nil, err
		}

		if selected[id] == recordingID {
			selection := result[id]
			selection.Add(award)
			result[id] = selection
		}
	}

	return result, rows.Err()
}
