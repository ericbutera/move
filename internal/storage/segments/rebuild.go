package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
)

// ActivityPage bounds historical matching by stable activity IDs. New imports run
// their own matching after selection, covering uploads racing this scan.
func (repository *Repository) ActivityPage(ctx context.Context, owner, after uuid.UUID,
) (result []activity.Reference, resultErr error) {
	rows, err := repository.client.QueryContext(ctx, `SELECT id,recording_id,recording_sha256 FROM activities
 WHERE user_pid=$1 AND id>$2 AND deleted_at IS NULL ORDER BY id LIMIT 25`, owner, after)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []activity.Reference{}

	for rows.Next() {
		reference := activity.Reference{UserID: owner}
		if err := rows.Scan(&reference.ID, &reference.RecordingID, &reference.SHA256); err != nil {
			return nil, err
		}

		result = append(result, reference)
	}

	return result, rows.Err()
}
