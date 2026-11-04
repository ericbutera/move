package recordings

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

// writeEvents stores discrete events emitted by the recording device, such as
// timer start/stop messages. Kind identifies the event (timer); Type describes
// the transition (start/stop). These are source observations, separate from
// Temporal workflow events and the regular time/GPS/sensor sample rows.
// event_no preserves source order even when timestamps are equal or unavailable.
func writeEvents(ctx context.Context, client *ent.Client, id uuid.UUID, events []activity.Event) error {
	columns := []string{"recording_id", "event_no", "recorded_at", "recorded_at_ns", "kind", "event_type"}

	for offset := 0; offset < len(events); offset += batchSize {
		rows := make([][]any, 0, batchSize)

		for index := offset; index < min(offset+batchSize, len(events)); index++ {
			event := events[index]
			rows = append(rows, []any{
				id, index, timestamp.Microseconds(event.Time), timestamp.Nanoseconds(event.Time), event.Kind, event.Type,
			})
		}

		if err := insertRows(ctx, client, "recording_events", columns, rows); err != nil {
			return err
		}
	}

	return nil
}

// readEvents restores the original event order and timestamp precision for a
// recording read/export. The decoder has already applied timer boundaries to
// sample break flags; reading these rows does not recalculate those breaks.
func readEvents(ctx context.Context, client *ent.Client, id uuid.UUID) (result []activity.Event, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT recorded_at, recorded_at_ns, kind, event_type
 FROM recording_events WHERE recording_id = $1 ORDER BY event_no`, id)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []activity.Event{}

	for rows.Next() {
		event, remainder := activity.Event{}, 0

		if err := rows.Scan(&event.Time, &remainder, &event.Kind, &event.Type); err != nil {
			return nil, err
		}

		event.Time = timestamp.RestoreTime(event.Time, remainder)
		result = append(result, event)
	}

	return result, rows.Err()
}
