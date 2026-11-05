// Package segmentstate invalidates saved matching summaries when their inputs change.
package segmentstate

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

// LockDefinitionChanges precedes definition writes and summary invalidation.
// The existing owner row fences concurrent summary publication without a version.
func LockDefinitionChanges(ctx context.Context, client *ent.Client, owner uuid.UUID) error {
	_, err := client.ExecContext(ctx, "SELECT pid FROM users WHERE pid=$1 FOR NO KEY UPDATE", owner)

	return err
}

// LockDefinitionReads allows publishers to run concurrently with each other.
func LockDefinitionReads(ctx context.Context, client *ent.Client, owner uuid.UUID) error {
	_, err := client.ExecContext(ctx, "SELECT pid FROM users WHERE pid=$1 FOR SHARE", owner)

	return err
}

// InvalidateOwner runs only when a definition is actually created or deleted.
func InvalidateOwner(ctx context.Context, client *ent.Client, owner uuid.UUID) error {
	_, err := client.ExecContext(ctx, "DELETE FROM recording_match_summaries WHERE user_pid=$1", owner)

	return err
}

// InvalidateRecording never changes another activity's readiness.
func InvalidateRecording(ctx context.Context, client *ent.Client, reference activity.Reference) error {
	_, err := client.ExecContext(ctx,
		"DELETE FROM recording_match_summaries WHERE activity_id=$1 AND recording_id=$2", reference.ID, reference.RecordingID)

	return err
}
