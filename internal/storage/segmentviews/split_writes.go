package segmentviews

import (
	"context"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

const splitAvailabilityBatchSize = 1000

func writeSplitPublication(ctx context.Context, client *ent.Client, owner, id uuid.UUID, result segment.SplitPublication) error {
	_, err := client.ExecContext(ctx, `INSERT INTO segment_split_summaries
 (segment_id,split_count,user_pid,effort_count,theoretical_seconds,reference_effort_id,calculated_at)
 VALUES($1,$2,$3,$4,$5,$6,CURRENT_TIMESTAMP) ON CONFLICT(segment_id,user_pid,split_count) DO UPDATE SET
 effort_count=EXCLUDED.effort_count,theoretical_seconds=EXCLUDED.theoretical_seconds,
 reference_effort_id=EXCLUDED.reference_effort_id,calculated_at=EXCLUDED.calculated_at`,
		id, result.Count, owner, len(result.Attempts), result.TheoreticalSeconds, result.ReferenceID)
	if err != nil {
		return err
	}

	if len(result.Bests) > 0 {
		if err := writeSplitBests(ctx, client, owner, id, result.Bests); err != nil {
			return err
		}
	}

	for offset := 0; offset < len(result.Attempts); offset += splitAvailabilityBatchSize {
		if err := writeSplitAvailability(ctx, client, result.Attempts[offset:min(offset+splitAvailabilityBatchSize, len(result.Attempts))]); err != nil {
			return err
		}
	}

	return nil
}

func writeSplitBests(ctx context.Context, client *ent.Client, owner, id uuid.UUID, bests []segment.SplitBest) error {
	insert := sql.Dialect(dialect.Postgres).Insert("segment_split_bests").Columns(
		"segment_id", "split_count", "section_no", "position", "user_pid", "effort_id", "activity_id", "recording_id", "seconds", "average_speed_mps")
	for _, best := range bests {
		insert.Values(id, best.Split.Count, best.Split.Section, best.Position, owner, best.Effort.ID,
			best.Effort.ActivityID, best.Effort.RecordingID, best.Split.Seconds, best.Split.AverageSpeed)
	}

	query, args := insert.Query()
	_, err := client.ExecContext(ctx, query, args...)

	return err
}
