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

type earnedAward struct {
	id, activityID, recordingID uuid.UUID
	startedAt                   time.Time
	startedAtNS                 int
	seconds                     float64
	kind                        string
}

// Matching has already published current ownership and exact effort timing.
// Award finalization never loads activities, recordings or raw observations.
func readHistoricalAwards(ctx context.Context, client *ent.Client, owner, id uuid.UUID,
) (awards []earnedAward, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT id,activity_id,recording_id,started_at,started_at_ns,duration_seconds
 FROM segment_efforts WHERE segment_id=$1 AND user_pid=$2 AND started_at IS NOT NULL AND duration_seconds>0
 ORDER BY started_at,started_at_ns,id`, id, owner)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	var best segment.PersonalBest

	for rows.Next() {
		var award earnedAward

		if err := rows.Scan(&award.id, &award.activityID, &award.recordingID,
			&award.startedAt, &award.startedAtNS, &award.seconds); err != nil {
			return nil, err
		}

		award.kind = best.Award(award.seconds)
		if award.kind != segment.AwardNone {
			awards = append(awards, award)
		}
	}

	return awards, rows.Err()
}

func writeHistoricalAwards(ctx context.Context, client *ent.Client, owner, id uuid.UUID, awards []earnedAward) error {
	for offset := 0; offset < len(awards); offset += 1000 {
		insert := sql.Dialect(dialect.Postgres).Insert("segment_awards").Columns(
			"effort_id", "kind", "activity_id", "recording_id", "segment_id", "user_pid",
			"started_at", "started_at_ns", "duration_seconds")
		for _, award := range awards[offset:min(offset+1000, len(awards))] {
			insert.Values(award.id, award.kind, award.activityID, award.recordingID, id, owner,
				award.startedAt, award.startedAtNS, award.seconds)
		}

		query, args := insert.Query()
		if _, err := client.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}

	return nil
}
