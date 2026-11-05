package heatmaps

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
)

// InitializeContribution runs in the selection transaction. Eligible rows without
// geometry are pending; a duplicate source cannot reset a completed contribution.
func InitializeContribution(ctx context.Context, client *ent.Client, reference activity.Reference) error {
	_, err := client.ExecContext(ctx, `INSERT INTO heatmap_contributions
 (activity_id,recording_id,user_pid,recording_sha256,sport,started_at,eligible)
 SELECT a.id,a.recording_id,a.user_pid,a.recording_sha256,a.sport,a.started_at,
 (a.sport=ANY($5) OR (a.sport=$7 AND EXISTS(SELECT 1 FROM recording_sessions s
 JOIN route_parts p ON p.recording_id=s.recording_id AND p.first_sample>=s.first_sample
 AND p.last_sample<s.first_sample+s.sample_count
 WHERE s.recording_id=r.id AND s.sport=ANY($5) AND s.indoor IS NOT TRUE AND s.virtual IS NOT TRUE)))
 AND r.indoor IS NOT TRUE AND r.virtual IS NOT TRUE AND d.source_part_count>0
 FROM activities a JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 JOIN recording_route_displays d ON d.recording_id=r.id
 WHERE a.id=$1 AND a.user_pid=$2 AND a.recording_id=$3 AND a.recording_sha256=$4
 AND a.deleted_at IS NULL AND r.user_pid=a.user_pid AND r.stage=$6
 ON CONFLICT(activity_id) DO NOTHING`, reference.ID, reference.UserID, reference.RecordingID,
		reference.SHA256, activity.CyclingRouteSports(), activity.RecordingComplete, activity.SportMultisport)

	return err
}
