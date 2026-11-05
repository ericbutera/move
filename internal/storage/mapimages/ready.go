package mapimages

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
)

// Ready reports a complete preview pair for exactly the current owned selection.
func (repository *Repository) Ready(ctx context.Context, reference activity.Reference) (ready bool, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT count(*)=2 FROM activity_map_images m
 JOIN activities a ON a.id=m.activity_id AND a.recording_id=m.recording_id
 JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 WHERE a.id=$1 AND a.user_pid=$2 AND a.recording_id=$3 AND a.recording_sha256=$4
 AND a.deleted_at IS NULL AND m.theme IN ('light','dark')`,
		reference.ID, reference.UserID, reference.RecordingID, reference.SHA256)
	if err != nil {
		return false, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		return false, rows.Err()
	}

	if err := rows.Scan(&ready); err != nil {
		return false, err
	}

	return ready, rows.Err()
}
