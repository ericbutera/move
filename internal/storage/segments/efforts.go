package segments

import (
	"context"
	"strconv"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

// The guarded matching transaction supplies current ownership and exact source time.
func writeEfforts(ctx context.Context, client *ent.Client, reference activity.Reference,
	id uuid.UUID, efforts []segment.Effort,
) error {
	for offset := 0; offset < len(efforts); offset += 1000 {
		insert := sql.Dialect(dialect.Postgres).Insert("segment_efforts").Columns(
			"id", "segment_id", "recording_id", "activity_id", "user_pid", "started_at", "started_at_ns",
			"first_sample", "last_sample", "distance_m", "duration_seconds", "ascent_m", "average_grade_percent")

		for _, effort := range efforts[offset:min(offset+1000, len(efforts))] {
			key := id.String() + ":" + strconv.Itoa(effort.FirstSample) + ":" + strconv.Itoa(effort.LastSample)
			insert.Values(uuid.NewSHA1(reference.RecordingID, []byte(key)), id, reference.RecordingID,
				reference.ID, reference.UserID, timestamp.Microseconds(effort.StartedAt), timestamp.Nanoseconds(effort.StartedAt),
				effort.FirstSample, effort.LastSample, effort.DistanceMeters, effort.DurationSeconds,
				effort.AscentM, effort.AverageGradePercent)
		}

		query, args := insert.Query()
		if _, err := client.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}

	return nil
}
