package activities

import (
	"context"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func saveZoneDurations(ctx context.Context, client *ent.Client, id uuid.UUID, analysis recording.ZoneAnalysis) error {
	insert := sql.Dialect(dialect.Postgres).Insert("heart_rate_zone_durations").Columns("recording_id", "session_no", "zone", "lower_exclusive_bpm", "upper_inclusive_bpm", "duration_seconds", "share_percent")
	count := 0

	for session := activity.WholeRecordingZones; session < len(analysis.Sessions); session++ {
		distribution := analysis.Recording
		if session != activity.WholeRecordingZones {
			distribution = analysis.Sessions[session]
		}

		for _, zone := range distribution.Zones {
			insert.Values(id, session, zone.Zone, zone.LowerExclusiveBPM, zone.UpperInclusiveBPM, zone.DurationSeconds, zone.SharePercent)

			count++
		}
	}

	if count == 0 {
		return nil
	}

	query, args := insert.Query()
	_, err := client.ExecContext(ctx, query, args...)

	return err
}
