package recordings

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func summarizeSaved(ctx context.Context, client *ent.Client, value *activity.Recording, id uuid.UUID) error {
	if value.ContinuityVersion >= 2 {
		decisions, err := readSampleDecisions(ctx, client, id)
		if err != nil {
			return err
		}

		return recording.SummarizeProjected(value, decisions)
	}

	edges, err := readMetricContinuity(ctx, client, id, value.ContinuityVersion)
	if err != nil {
		return err
	}

	return recording.SummarizeSaved(value, edges)
}

// Version-zero snapshots predate the flags; preserve their source-break semantics.
func readMetricContinuity(ctx context.Context, client *ent.Client, id uuid.UUID, version int,
) (result []bool, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT sample_no,
 CASE WHEN $2=0 THEN NOT break_before ELSE metrics_continuous END
 FROM activity_samples WHERE recording_id=$1 ORDER BY sample_no LIMIT $3`,
		id, version, recording.MaxSamples+1)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []bool{}

	for rows.Next() {
		var (
			index     int
			connected bool
		)

		if err := rows.Scan(&index, &connected); err != nil {
			return nil, err
		}

		if index != len(result) || index >= recording.MaxSamples {
			return nil, activity.ErrIncompleteRecording
		}

		result = append(result, connected)
	}

	return result, rows.Err()
}
