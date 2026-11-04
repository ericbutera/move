package activities

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/fitness"
	"github.com/google/uuid"
)

func invalidateOutputs(ctx context.Context, client *ent.Client, id, owner, recordingID uuid.UUID) error {
	if _, err := client.ExecContext(ctx,
		"DELETE FROM segment_match_results WHERE recording_id=$1", recordingID); err != nil {
		return err
	}

	for _, query := range []string{
		`DELETE FROM segment_standings WHERE effort_id IN(SELECT e.id FROM segment_efforts e
JOIN segments s ON s.id=e.segment_id WHERE s.user_pid=(SELECT user_pid FROM activities WHERE id=$1)
AND $2::uuid IS NOT NULL)`,
		`DELETE FROM segment_awards WHERE effort_id IN(SELECT e.id FROM segment_efforts e
JOIN segments s ON s.id=e.segment_id WHERE s.user_pid=(SELECT user_pid FROM activities WHERE id=$1)
AND $2::uuid IS NOT NULL)`,
		"DELETE FROM heatmap_contributions WHERE activity_id=$1 AND recording_id=$2",
		"DELETE FROM activity_map_images WHERE activity_id=$1 AND recording_id=$2",
		"DELETE FROM segment_efforts WHERE recording_id=$2 AND EXISTS(SELECT 1 FROM activities WHERE id=$1)",
	} {
		if _, err := client.ExecContext(ctx, query, id, recordingID); err != nil {
			return err
		}
	}

	return fitness.InvalidateActivity(ctx, client, owner, id)
}
