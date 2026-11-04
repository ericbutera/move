package segmentviews

import (
	"context"
	"errors"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

type earnedAward struct {
	id   uuid.UUID
	kind string
}

func readHistoricalAwards(ctx context.Context, client *ent.Client, owner, id uuid.UUID,
) (awards []earnedAward, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT e.id,e.duration_seconds FROM segment_efforts e
 JOIN activities a ON a.recording_id=e.recording_id AND a.deleted_at IS NULL
 JOIN recordings r ON r.id=e.recording_id AND r.sha256=a.recording_sha256
 JOIN activity_samples p ON p.recording_id=e.recording_id AND p.sample_no=e.first_sample
 WHERE e.segment_id=$1 AND a.user_pid=$2 AND p.recorded_at IS NOT NULL
 ORDER BY p.recorded_at,p.recorded_at_ns,e.id`, id, owner)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	var best segment.PersonalBest

	for rows.Next() {
		var (
			effort  uuid.UUID
			seconds *float64
		)
		if err := rows.Scan(&effort, &seconds); err != nil {
			return nil, err
		}

		if seconds != nil {
			if kind := best.Award(*seconds); kind != "" {
				awards = append(awards, earnedAward{id: effort, kind: kind})
			}
		}
	}

	return awards, rows.Err()
}

func writeHistoricalAwards(ctx context.Context, client *ent.Client, awards []earnedAward) error {
	for offset := 0; offset < len(awards); offset += 1000 {
		insert := sql.Dialect(dialect.Postgres).Insert("segment_awards").Columns("effort_id", "kind")
		for _, award := range awards[offset:min(offset+1000, len(awards))] {
			insert.Values(award.id, award.kind)
		}

		query, args := insert.Query()
		if _, err := client.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}

	return nil
}
