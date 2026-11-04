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

	return fitness.InvalidateActivity(ctx, client, owner, id)
}
