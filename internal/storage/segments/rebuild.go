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
	rows, err := repository.client.QueryContext(ctx, `SELECT a.id,a.recording_id,a.recording_sha256,
 a.schema_version,a.parser_version FROM activities a JOIN recordings r ON r.id=a.recording_id
 WHERE a.user_pid=$1 AND a.id>$2 AND a.deleted_at IS NULL AND r.schema_version=$3
 AND r.parser_version=$4 ORDER BY a.id LIMIT 25`, owner, after, activity.SchemaVersion, activity.ParserVersion)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []activity.Reference{}

	for rows.Next() {
		reference := activity.Reference{UserID: owner}
		if err := rows.Scan(&reference.ID, &reference.RecordingID, &reference.SHA256,
			&reference.SchemaVersion, &reference.ParserVersion); err != nil {
			return nil, err
		}

		result = append(result, reference)
	}

	return result, rows.Err()
}
