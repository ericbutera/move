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

func writeLaps(ctx context.Context, client *ent.Client, id uuid.UUID, laps []activity.Lap) error {
	columns := append([]string{
		"recording_id", "lap_no", "native_timestamp", "native_timestamp_ns",
		"started_at", "started_at_ns", "ended_at", "ended_at_ns",
		"first_sample", "sample_count",
	}, metricColumns()...)

	for offset := 0; offset < len(laps); offset += batchSize {
		rows := make([][]any, 0, batchSize)
		for index := offset; index < min(offset+batchSize, len(laps)); index++ {
			lap := laps[index]
			values := make([]any, 0, len(columns))
			values = append(values,
				id, index, timestamp.Microseconds(lap.NativeTimestamp), timestamp.Nanoseconds(lap.NativeTimestamp),
				timestamp.Microseconds(lap.StartedAt), timestamp.Nanoseconds(lap.StartedAt),
				timestamp.Microseconds(lap.EndedAt), timestamp.Nanoseconds(lap.EndedAt), lap.FirstSample, lap.SampleCount)
			rows = append(rows, append(values, metricValues(lap.Metrics)...))
		}

		if err := insertRows(ctx, client, "recording_laps", columns, rows); err != nil {
			return err
		}
	}

	return nil
}

func readLaps(ctx context.Context, client *ent.Client, id uuid.UUID) (result []activity.Lap, resultErr error) {
	rows, err := client.QueryContext(ctx,
		"SELECT native_timestamp,native_timestamp_ns,started_at,started_at_ns,"+
			"ended_at,ended_at_ns,first_sample,sample_count,"+
			strings.Join(metricColumns(), ",")+" FROM recording_laps WHERE recording_id=$1 ORDER BY lap_no", id)
	if err != nil {
		return nil, err
	}
	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []activity.Lap{}

	for rows.Next() {
		lap, startNS, endNS, nativeNS := activity.Lap{}, 0, 0, 0
		if err := scanMetrics(rows, &lap.Metrics, &lap.NativeTimestamp, &nativeNS,
			&lap.StartedAt, &startNS, &lap.EndedAt, &endNS,
			&lap.FirstSample, &lap.SampleCount); err != nil {
			return nil, err
		}

		lap.NativeTimestamp = timestamp.RestoreTime(lap.NativeTimestamp, nativeNS)
		lap.StartedAt, lap.EndedAt = timestamp.RestoreTime(lap.StartedAt, startNS), timestamp.RestoreTime(lap.EndedAt, endNS)
		result = append(result, lap)
	}

	return result, rows.Err()
}
