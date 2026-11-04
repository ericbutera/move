package segmentviews

import (
	"context"
	"errors"
	"time"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

type standing struct {
	id, activityID, recordingID uuid.UUID
	startedAt                   *time.Time
	seconds                     *float64
	startedAtNS, rank           int
}

func readStandings(ctx context.Context, client *ent.Client, owner, id uuid.UUID,
) (ranks []standing, result segment.Statistics, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT id,activity_id,recording_id,started_at,started_at_ns,duration_seconds
 FROM segment_efforts WHERE segment_id=$1 AND user_pid=$2 ORDER BY duration_seconds NULLS LAST,id`, id, owner)
	if err != nil {
		return nil, result, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	var standings segment.Standings

	for rows.Next() {
		var value standing
		if err := rows.Scan(&value.id, &value.activityID, &value.recordingID,
			&value.startedAt, &value.startedAtNS, &value.seconds); err != nil {
			return nil, result, err
		}

		value.rank = standings.Add(value.seconds)
		if value.rank > 0 {
			ranks = append(ranks, value)
		}
	}

	return ranks, standings.Statistics, rows.Err()
}

func writeStandings(ctx context.Context, client *ent.Client, owner, id uuid.UUID, ranks []standing) error {
	for offset := 0; offset < len(ranks); offset += 1000 {
		insert := sql.Dialect(dialect.Postgres).Insert("segment_standings").Columns(
			"effort_id", "rank", "activity_id", "recording_id", "segment_id", "user_pid",
			"started_at", "started_at_ns", "duration_seconds")
		for _, value := range ranks[offset:min(offset+1000, len(ranks))] {
			insert.Values(value.id, value.rank, value.activityID, value.recordingID, id, owner,
				value.startedAt, value.startedAtNS, value.seconds)
		}

		query, args := insert.Query()
		if _, err := client.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}

	return nil
}

func writeSummary(ctx context.Context, client *ent.Client, owner, id uuid.UUID, summary segment.Statistics) error {
	_, err := client.ExecContext(ctx, `INSERT INTO segment_summaries
 (segment_id,user_pid,effort_count,timed_effort_count,best_seconds,calculated_at)
 VALUES($1,$2,$3,$4,$5,CURRENT_TIMESTAMP) ON CONFLICT(segment_id) DO UPDATE SET
 effort_count=EXCLUDED.effort_count,timed_effort_count=EXCLUDED.timed_effort_count,
 best_seconds=EXCLUDED.best_seconds,calculated_at=EXCLUDED.calculated_at`,
		id, owner, summary.EffortCount, summary.TimedEffortCount, summary.BestSeconds)

	return err
}
