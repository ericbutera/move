package recordings

import (
	"context"
	"errors"
	"strings"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

func sessionColumns() []string {
	return []string{
		"native_timestamp", "native_timestamp_ns", "native_index", "native_first_lap", "native_lap_count",
		"source_sport", "source_subsport", "sport", "indoor", "virtual", "outdoor", "assisted", "bounds_conflict",
		"started_at", "started_at_ns", "ended_at", "ended_at_ns", "first_sample", "sample_count",
		"first_lap", "lap_count", "first_event", "event_count",
	}
}

func writeSessions(ctx context.Context, client *ent.Client, id uuid.UUID, sessions []activity.Session) error {
	columns := append([]string{"recording_id", "session_no"}, sessionColumns()...)
	columns = append(columns, metricColumns()...)

	for offset := 0; offset < len(sessions); offset += batchSize {
		rows := make([][]any, 0, batchSize)
		for index := offset; index < min(offset+batchSize, len(sessions)); index++ {
			session := sessions[index]
			values := make([]any, 0, len(columns))
			values = append(values,
				id, index, timestamp.Microseconds(session.NativeTimestamp), timestamp.Nanoseconds(session.NativeTimestamp),
				session.NativeIndex, session.NativeFirstLap, session.NativeLapCount,
				session.Sport, session.Subsport, session.NormalizedSport,
				session.Context.Indoor, session.Context.Virtual, session.Context.Outdoor, session.Assisted, session.BoundsConflict,
				timestamp.Microseconds(session.StartedAt), timestamp.Nanoseconds(session.StartedAt),
				timestamp.Microseconds(session.EndedAt), timestamp.Nanoseconds(session.EndedAt),
				session.FirstSample, session.SampleCount,
				session.FirstLap, session.LapCount, session.FirstEvent, session.EventCount)
			rows = append(rows, append(values, metricValues(session.Metrics)...))
		}

		if err := insertRows(ctx, client, "recording_sessions", columns, rows); err != nil {
			return err
		}
	}

	return nil
}

func readSessions(ctx context.Context, client *ent.Client, id uuid.UUID) ([]activity.Session, error) {
	return SessionPage(ctx, client, id, 0, activity.MaxSessions)
}

// SessionPage reads bounded saved declarations. Callers must authorize the selected recording first.
func SessionPage(ctx context.Context, client *ent.Client, id uuid.UUID, offset, limit int,
) (result []activity.Session, resultErr error) {
	if offset < 0 || limit < 1 || limit > activity.MaxSessions {
		return nil, activity.ErrInvalidReference
	}

	columns := append(append([]string{}, sessionColumns()...), metricColumns()...)

	rows, err := client.QueryContext(ctx, "SELECT "+strings.Join(columns, ",")+
		" FROM recording_sessions WHERE recording_id=$1 ORDER BY session_no LIMIT $2 OFFSET $3", id, limit, offset)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	for rows.Next() {
		session, startNS, endNS, nativeNS := activity.Session{}, 0, 0, 0
		if err := scanMetrics(rows, &session.Metrics, &session.NativeTimestamp, &nativeNS,
			&session.NativeIndex, &session.NativeFirstLap, &session.NativeLapCount,
			&session.Sport, &session.Subsport, &session.NormalizedSport,
			&session.Context.Indoor, &session.Context.Virtual, &session.Context.Outdoor,
			&session.Assisted, &session.BoundsConflict,
			&session.StartedAt, &startNS, &session.EndedAt, &endNS,
			&session.FirstSample, &session.SampleCount, &session.FirstLap, &session.LapCount,
			&session.FirstEvent, &session.EventCount); err != nil {
			return nil, err
		}

		session.NativeTimestamp = timestamp.RestoreTime(session.NativeTimestamp, nativeNS)
		session.StartedAt = timestamp.RestoreTime(session.StartedAt, startNS)
		session.EndedAt = timestamp.RestoreTime(session.EndedAt, endNS)
		result = append(result, session)
	}

	return result, rows.Err()
}
