package activities

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/activityachievement"
	"github.com/ericbutera/move/internal/storage/fitness"
	"github.com/google/uuid"
)

func invalidateOutputs(ctx context.Context, client *ent.Client, id, owner, recordingID uuid.UUID) error {
	// The recording key and foreign keys identify only this input's derived rows.
	// Cascades remove its efforts, points, standings and awards; the enclosing
	// operation's finalizer refreshes other activities' ranks and awards once.
	for _, table := range []string{"segment_global_matches", "segment_overall_awards", "segment_match_results", "recording_climb_results", "recording_heart_rate_zones"} {
		if _, err := client.ExecContext(ctx, "DELETE FROM "+table+" WHERE recording_id=$1", recordingID); err != nil {
			return err
		}
	}

	for _, query := range []string{
		"DELETE FROM recording_match_summaries WHERE activity_id=$1 AND recording_id=$2",
		"DELETE FROM heatmap_contributions WHERE activity_id=$1 AND recording_id=$2",
		"DELETE FROM activity_map_images WHERE activity_id=$1 AND recording_id=$2",
	} {
		if _, err := client.ExecContext(ctx, query, id, recordingID); err != nil {
			return err
		}
	}

	if _, err := client.ActivityAchievement.Delete().Where(activityachievement.IDEQ(id),
		activityachievement.RecordingIDEQ(recordingID)).Exec(ctx); err != nil {
		return err
	}

	return fitness.InvalidateActivity(ctx, client, owner, id)
}
