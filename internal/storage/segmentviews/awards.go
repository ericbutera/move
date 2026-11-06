package segmentviews

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

// publishEarnedAwards copies the import's frozen result; later ranks never erase it.
func publishEarnedAwards(ctx context.Context, client *ent.Client, owner, id uuid.UUID) error {
	// Copy the frozen projection in one statement without reading it back into Go.
	_, err := client.ExecContext(ctx, `INSERT INTO segment_awards
 (effort_id,kind,activity_id,recording_id,segment_id,user_pid,started_at,started_at_ns,duration_seconds,personal_rank)
 SELECT e.id,e.earned_award,e.activity_id,e.recording_id,e.segment_id,e.user_pid,e.started_at,e.started_at_ns,e.duration_seconds,e.earned_personal_rank
 FROM segment_efforts e WHERE e.segment_id=$1 AND e.user_pid=$2 AND e.earned_award IS NOT NULL
 AND NOT EXISTS(SELECT 1 FROM segment_awards w WHERE w.effort_id=e.id)
 ON CONFLICT(effort_id) DO NOTHING`, id, owner)

	return err
}
