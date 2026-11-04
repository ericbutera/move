package segments

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
)

// Read one bounded batch of published summaries; never derive history on GET.
func (repository *Repository) statistics(ctx context.Context, owner uuid.UUID,
	segments []segment.SavedSegment,
) (resultErr error) {
	if len(segments) == 0 {
		return nil
	}

	ids := make([]uuid.UUID, len(segments))
	indexes := make(map[uuid.UUID]int, len(segments))

	for index, saved := range segments {
		ids[index] = saved.ID
		indexes[saved.ID] = index
	}

	rows, err := repository.client.QueryContext(ctx, `SELECT segment_id,effort_count,timed_effort_count,
 best_seconds,calculated_at
 FROM segment_summaries WHERE user_pid=$1 AND segment_id=ANY($2)`, owner, ids)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		var id uuid.UUID

		var value segment.Statistics

		if err := rows.Scan(&id, &value.EffortCount, &value.TimedEffortCount,
			&value.BestSeconds, &value.CalculatedAt); err != nil {
			return err
		}

		value.CalculatedAt = value.CalculatedAt.UTC()
		segments[indexes[id]].Statistics = &value
	}

	return rows.Err()
}
