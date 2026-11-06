package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func readOverallAchievementSelections(ctx context.Context, client *ent.Client, references []activity.Reference) (result map[uuid.UUID]activity.AchievementSelection, resultErr error) {
	result = make(map[uuid.UUID]activity.AchievementSelection, len(references))

	ids, recordings := make([]uuid.UUID, 0, len(references)), make([]uuid.UUID, 0, len(references))
	for _, reference := range references {
		ids = append(ids, reference.ID)
		recordings = append(recordings, reference.RecordingID)
	}

	rows, err := client.QueryContext(ctx, `SELECT w.activity_id,w.effort_id,w.segment_id,w.rank,w.segment_title FROM segment_overall_awards w
 JOIN unnest($1::uuid[],$2::uuid[]) requested(activity_id,recording_id) USING(activity_id,recording_id)
 WHERE w.user_pid=$3 ORDER BY w.activity_id,w.started_at,w.started_at_ns,w.effort_id`, ids, recordings, references[0].UserID)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var id uuid.UUID

		var highlight activity.AchievementHighlight
		if err := rows.Scan(&id, &highlight.EffortID, &highlight.SegmentID, &highlight.OverallRank, &highlight.SegmentTitle); err != nil {
			return nil, err
		}

		selection := result[id]
		selection.Add(highlight)
		result[id] = selection
	}

	return result, rows.Err()
}
