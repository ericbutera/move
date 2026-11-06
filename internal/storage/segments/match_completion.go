package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/google/uuid"
)

func matchPublished(ctx context.Context, client *ent.Client, recordingID, segmentID uuid.UUID) (found bool, resultErr error) {
	rows, err := client.QueryContext(ctx, "SELECT 1 FROM segment_match_results WHERE recording_id=$1 AND segment_id=$2", recordingID, segmentID)
	if err != nil {
		return false, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	return rows.Next(), rows.Err()
}

func lockMatchPublication(ctx context.Context, client *ent.Client, reference activity.Reference, definition segment.Reference, sport activity.Sport, rematch bool) (bool, error) {
	id := definition.ID
	// Serialize replacements on this recording; transactions never nest segment locks.
	if err := recordings.LockOutputs(ctx, client, reference.RecordingID); err != nil {
		return false, err
	}

	selected, err := selectedActivity(ctx, client, reference)
	if errors.Is(err, activity.ErrNotFound) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if selected.Sport != sport {
		return false, nil
	}

	exists, err := lockDefinition(ctx, client, definition)
	if err != nil || !exists {
		return false, err
	}

	if !rematch {
		found, err := matchPublished(ctx, client, reference.RecordingID, id)
		if err != nil || found {
			return false, err
		}
	}

	return true, nil
}
