package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

// RegenerationRiders includes uploaders and every rider with selected saved
// results, including zeros left after removing a previously positive effort.
func (repository *Repository) RegenerationRiders(ctx context.Context, ids []uuid.UUID, after uuid.UUID) (result []uuid.UUID, resultErr error) {
	if len(ids) == 0 || len(ids) > segment.MaxRegenerationSegments {
		return nil, segment.ErrInvalidReference
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT user_pid FROM (
 SELECT user_pid FROM segments WHERE id=ANY($1::uuid[])
 UNION SELECT a.user_pid FROM activities a JOIN segment_match_results m ON m.recording_id=a.recording_id
 WHERE m.segment_id=ANY($1::uuid[]) AND a.deleted_at IS NULL
 UNION SELECT a.user_pid FROM activities a JOIN segment_global_matches m ON m.recording_id=a.recording_id
 WHERE m.segment_id=ANY($1::uuid[]) AND a.deleted_at IS NULL
 ) riders WHERE user_pid>$2 ORDER BY user_pid LIMIT 25`, ids, after)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []uuid.UUID{}

	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}

		result = append(result, id)
	}

	return result, rows.Err()
}
