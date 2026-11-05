package segmentviews

import (
	"context"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

func yearlyBests(ranks []standing) []segment.YearlyBest {
	var bests segment.YearlyBests

	for _, rank := range ranks {
		if rank.startedAt == nil || rank.seconds == nil {
			continue
		}

		bests.Add(segment.YearlyBest{
			EffortID: rank.id, ActivityID: rank.activityID, RecordingID: rank.recordingID,
			StartedAt: *timestamp.RestoreTime(rank.startedAt, rank.startedAtNS), DurationSeconds: *rank.seconds,
		})
	}

	return bests.Results()
}

func writeYearlyBests(ctx context.Context, client *ent.Client, owner, id uuid.UUID, years []segment.YearlyBest) error {
	if _, err := client.ExecContext(ctx, "DELETE FROM segment_yearly_bests WHERE segment_id=$1 AND user_pid=$2", id, owner); err != nil {
		return err
	}

	for offset := 0; offset < len(years); offset += 1000 {
		insert := sql.Dialect(dialect.Postgres).Insert("segment_yearly_bests").Columns(
			"segment_id", "user_pid", "year", "effort_id", "activity_id", "recording_id", "started_at", "started_at_ns",
			"duration_seconds", "improvement_previous_seconds", "improvement_first_seconds")
		for _, best := range years[offset:min(offset+1000, len(years))] {
			insert.Values(id, owner, best.Year, best.EffortID, best.ActivityID, best.RecordingID,
				timestamp.Microseconds(&best.StartedAt), timestamp.Nanoseconds(&best.StartedAt), best.DurationSeconds,
				best.ImprovementPreviousSeconds, best.ImprovementFirstSeconds)
		}

		query, args := insert.Query()
		if _, err := client.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}

	return nil
}
