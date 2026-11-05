package recordings

import (
	"context"
	"errors"
	"fmt"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/spatial"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

const batchSize = 1000

func insertRows(ctx context.Context, client *ent.Client, table string, columns []string, rows [][]any) error {
	if len(rows) == 0 {
		return nil
	}

	insert := sql.Dialect(dialect.Postgres).Insert(table).Columns(columns...)

	for _, row := range rows {
		insert.Values(row...)
	}

	query, arguments := insert.Query()

	_, err := client.ExecContext(ctx, query, arguments...)

	return err
}

func writeSamples(ctx context.Context, client *ent.Client, id uuid.UUID, value activity.Recording) error {
	samples := value.Samples

	decisions := sampleDecisions(value)

	columns := []string{
		"recording_id", "sample_no", "recorded_at", "recorded_at_ns", "position",
		"elevation_m", "distance_m", "heart_rate_bpm", "cadence_rpm", "power_w", "speed_mps", "temperature_c",
		"break_before", "part_no", "gps_accepted", "metrics_continuous", "continuity_reason",
		"gps_previous_sample", "elevation_previous_sample", "distance_previous_sample",
		"distance_delta_m", "distance_delta_source", "progress_m",
		"progress_part_no", "progress_estimated", "progress_status",
	}

	for offset := 0; offset < len(samples); offset += batchSize {
		rows := make([][]any, 0, batchSize)

		for index := offset; index < min(offset+batchSize, len(samples)); index++ {
			point := samples[index]

			step := decisions[index]

			var position any

			if point.Latitude != nil && point.Longitude != nil {
				wkt := fmt.Sprintf("POINT(%g %g)", *point.Longitude, *point.Latitude)

				position = sql.ExprFunc(func(builder *sql.Builder) {
					builder.WriteString("ST_GeomFromText(").Arg(wkt).WriteString(", ").Arg(spatial.SRIDWGS84).WriteString(")")
				})
			}

			rows = append(rows, []any{
				id, index, timestamp.Microseconds(point.Time), timestamp.Nanoseconds(point.Time), position,
				point.Elevation, point.Distance, point.HeartRate, point.Cadence, point.Power, point.Speed, point.Temperature,
				point.Break, step.PartNo, step.GPSAccepted, step.MetricsContinuous, step.Reason,
				step.GPSPrevious, step.ElevationPrevious, step.DistancePrevious,
				step.DistanceDelta, step.DistanceSource, step.Progress,
				step.ProgressPart, step.ProgressEstimated, step.ProgressStatus,
			})
		}

		if err := insertRows(ctx, client, "activity_samples", columns, rows); err != nil {
			return err
		}
	}

	return nil
}

func readSamples(ctx context.Context, client *ent.Client, id uuid.UUID) ([]activity.Sample, error) {
	return sampleWindow(ctx, client, id, 0, 1000000)
}

func sampleWindow(ctx context.Context, client *ent.Client, id uuid.UUID, first, count int,
) (result []activity.Sample, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT recorded_at, recorded_at_ns, ST_Y(position), ST_X(position),
 elevation_m, distance_m, heart_rate_bpm, cadence_rpm, power_w, speed_mps, temperature_c, break_before
 FROM activity_samples WHERE recording_id = $1 AND sample_no >= $2 ORDER BY sample_no LIMIT $3`, id, first, count)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []activity.Sample{}

	for rows.Next() {
		point, remainder := activity.Sample{}, 0

		if err := rows.Scan(&point.Time, &remainder, &point.Latitude, &point.Longitude,
			&point.Elevation, &point.Distance, &point.HeartRate, &point.Cadence, &point.Power, &point.Speed,
			&point.Temperature, &point.Break); err != nil {
			return nil, err
		}

		point.Time = timestamp.RestoreTime(point.Time, remainder)

		result = append(result, point)
	}

	return result, rows.Err()
}
