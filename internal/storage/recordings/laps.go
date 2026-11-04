package recordings

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

func writeLaps(ctx context.Context, client *ent.Client, id uuid.UUID, laps []activity.Lap) error {
	columns := []string{
		"recording_id", "lap_no", "started_at", "started_at_ns", "ended_at", "ended_at_ns",
		"first_sample",
		"sample_count",
		"distance_m",
		"distance_source",
		"elapsed_seconds",
		"elapsed_source",
		"timer_seconds",
		"timer_source",
		"moving_seconds",
		"moving_source",
		"ascent_m",
		"ascent_source",
		"descent_m",
		"descent_source",
		"average_speed_mps", "average_speed_source",
		"average_heart_rate_bpm", "average_heart_rate_source",
		"max_heart_rate_bpm", "max_heart_rate_source",
		"energy_j", "energy_source",
		"max_speed_mps", "max_speed_source",
		"average_cadence_rpm", "average_cadence_source",
		"max_cadence_rpm", "max_cadence_source",
		"average_power_w", "average_power_source",
		"max_power_w", "max_power_source",
	}

	for offset := 0; offset < len(laps); offset += batchSize {
		rows := make([][]any, 0, batchSize)

		for index := offset; index < min(offset+batchSize, len(laps)); index++ {
			lap := laps[index]
			rows = append(rows, []any{
				id, index, timestamp.Microseconds(lap.StartedAt), timestamp.Nanoseconds(lap.StartedAt),
				timestamp.Microseconds(lap.EndedAt), timestamp.Nanoseconds(lap.EndedAt), lap.FirstSample, lap.SampleCount,
				lap.Metrics.Distance, provenance(lap.Metrics, "distance"),
				lap.Metrics.Elapsed, provenance(lap.Metrics, "elapsed"),
				lap.Metrics.Timer, provenance(lap.Metrics, "timer"),
				lap.Metrics.Moving, provenance(lap.Metrics, "moving"),
				lap.Metrics.Ascent, provenance(lap.Metrics, "ascent"),
				lap.Metrics.Descent, provenance(lap.Metrics, "descent"),
				lap.Metrics.AverageSpeed, provenance(lap.Metrics, "average_speed"),
				lap.Metrics.AverageHeartRate, provenance(lap.Metrics, "average_heart_rate"),
				lap.Metrics.MaxHeartRate, provenance(lap.Metrics, "max_heart_rate"),
				lap.Metrics.Energy, provenance(lap.Metrics, "energy"),
				lap.Metrics.MaxSpeed, provenance(lap.Metrics, "max_speed"),
				lap.Metrics.AverageCadence, provenance(lap.Metrics, "average_cadence"),
				lap.Metrics.MaxCadence, provenance(lap.Metrics, "max_cadence"),
				lap.Metrics.AveragePower, provenance(lap.Metrics, "average_power"),
				lap.Metrics.MaxPower, provenance(lap.Metrics, "max_power"),
			})
		}

		if err := insertRows(ctx, client, "recording_laps", columns, rows); err != nil {
			return err
		}
	}

	return nil
}

func readLaps(ctx context.Context, client *ent.Client, id uuid.UUID) (result []activity.Lap, resultErr error) {
	rows, err := client.QueryContext(ctx, `SELECT started_at, started_at_ns, ended_at, ended_at_ns, first_sample,
 sample_count,
 distance_m,
 distance_source,
 elapsed_seconds,
 elapsed_source,
 timer_seconds,
 timer_source,
 moving_seconds,
 moving_source,
 ascent_m,
 ascent_source,
 descent_m,
 descent_source, average_speed_mps, average_speed_source,
 average_heart_rate_bpm, average_heart_rate_source,
 max_heart_rate_bpm, max_heart_rate_source,
 energy_j, energy_source,
 max_speed_mps, max_speed_source,
 average_cadence_rpm, average_cadence_source,
 max_cadence_rpm, max_cadence_source,
 average_power_w, average_power_source,
 max_power_w, max_power_source
 FROM recording_laps WHERE recording_id = $1 ORDER BY lap_no`,
		id)
	if err != nil {
		return nil, err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	result = []activity.Lap{}

	for rows.Next() {
		lap, startNS, endNS := activity.Lap{}, 0, 0
		sources := make([]*string, 15)

		if err := rows.Scan(&lap.StartedAt, &startNS, &lap.EndedAt, &endNS, &lap.FirstSample, &lap.SampleCount,
			&lap.Metrics.Distance, &sources[0],
			&lap.Metrics.Elapsed, &sources[1],
			&lap.Metrics.Timer, &sources[2],
			&lap.Metrics.Moving, &sources[3],
			&lap.Metrics.Ascent, &sources[4],
			&lap.Metrics.Descent, &sources[5],
			&lap.Metrics.AverageSpeed, &sources[6],
			&lap.Metrics.AverageHeartRate, &sources[7],
			&lap.Metrics.MaxHeartRate, &sources[8],
			&lap.Metrics.Energy, &sources[9],
			&lap.Metrics.MaxSpeed, &sources[10],
			&lap.Metrics.AverageCadence, &sources[11],
			&lap.Metrics.MaxCadence, &sources[12],
			&lap.Metrics.AveragePower, &sources[13],
			&lap.Metrics.MaxPower, &sources[14]); err != nil {
			return nil, err
		}

		lap.StartedAt, lap.EndedAt = timestamp.RestoreTime(lap.StartedAt, startNS), timestamp.RestoreTime(lap.EndedAt, endNS)
		lap.Metrics.Provenance = map[string]string{}

		for index, name := range []string{
			"distance", "elapsed", "timer", "moving", "ascent", "descent",
			"average_speed", "average_heart_rate", "max_heart_rate", "energy", "max_speed",
			"average_cadence", "max_cadence", "average_power", "max_power",
		} {
			if sources[index] != nil {
				lap.Metrics.Provenance[name] = *sources[index]
			}
		}

		result = append(result, lap)
	}

	return result, rows.Err()
}
