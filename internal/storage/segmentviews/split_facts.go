package segmentviews

import (
	"context"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/timestamp"
)

func saveEffortSplits(ctx context.Context, client *ent.Client, reference activity.Reference, effort effortWindow, splits []segment.EffortSplit) error {
	if _, err := client.ExecContext(ctx, "DELETE FROM segment_split_efforts WHERE effort_id=$1", effort.ID); err != nil {
		return err
	}

	if len(splits) == 0 {
		return nil
	}

	parents := sql.Dialect(dialect.Postgres).Insert("segment_split_efforts").Columns(
		"effort_id", "split_count", "user_pid", "segment_id", "activity_id", "recording_id", "started_at", "started_at_ns", "duration_seconds")
	for _, count := range segment.SupportedSplitCounts() {
		parents.Values(effort.ID, count, reference.UserID, effort.SegmentID, reference.ID, reference.RecordingID,
			timestamp.Microseconds(effort.StartedAt), timestamp.Nanoseconds(effort.StartedAt), effort.DurationSeconds)
	}

	query, args := parents.Query()
	if _, err := client.ExecContext(ctx, query, args...); err != nil {
		return err
	}

	insert := sql.Dialect(dialect.Postgres).Insert("segment_effort_splits").Columns(
		"effort_id", "split_count", "section_no", "seconds", "distance_m", "average_speed_mps")
	for _, split := range splits {
		insert.Values(effort.ID, split.Count, split.Section, split.Seconds, split.DistanceMeters, split.AverageSpeed)
	}

	query, args = insert.Query()
	_, err := client.ExecContext(ctx, query, args...)

	return err
}
