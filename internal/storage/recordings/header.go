package recordings

import (
	"context"
	stdsql "database/sql"
	"errors"
	"maps"
	"slices"
	"time"

	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/timestamp"
	"github.com/google/uuid"
)

// createHeader stores native details beside observations, initially unselected.
func createHeader(ctx context.Context, client *ent.Client, value activity.Recording,
	reference activity.Reference,
) (resultErr error) {
	fields := outputFields(value, reference)
	maps.Copy(fields, map[string]any{
		"id": reference.RecordingID, "user_pid": value.Source.UserID,
		"source_sha256": value.Source.SHA256, "source_uri": value.Source.RawActivity,
		"source": value.Source.Source, "source_id": value.Source.SourceID,

		"original_filename": value.Source.OriginalFilename, "kind": value.Kind,
		"stage": activity.RecordingSamples, "created_at": time.Now(),
	})

	if value.Source.Metadata != nil {
		fields["metadata_uri"], fields["metadata_sha256"] = value.Source.Metadata.URI, value.Source.Metadata.SHA256
	}

	columns := slices.Sorted(maps.Keys(fields))

	values := make([]any, 0, len(columns))

	for _, column := range columns {
		values = append(values, fields[column])
	}

	insert := sql.Dialect(dialect.Postgres).Insert("recordings").Columns(columns...).Values(values...).
		OnConflict(sql.ConflictColumns("id"), sql.DoNothing()).Returning("id")

	query, arguments := insert.Query()

	rows, err := client.QueryContext(ctx, query, arguments...)
	if err != nil {
		return err
	}

	defer func() { resultErr = errors.Join(resultErr, rows.Close()) }()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}

		return stdsql.ErrNoRows
	}

	return nil
}

func updateHeader(ctx context.Context, client *ent.Client, value activity.Recording,
	reference activity.Reference, stage int,
) error {
	update := sql.Dialect(dialect.Postgres).Update("recordings").Where(sql.EQ("id", reference.RecordingID))

	fields := outputFields(value, reference)

	fields["stage"] = stage

	for _, column := range slices.Sorted(maps.Keys(fields)) {
		update.Set(column, fields[column])
	}

	query, arguments := update.Query()

	_, err := client.ExecContext(ctx, query, arguments...)

	return err
}

func outputFields(value activity.Recording, reference activity.Reference) map[string]any {
	summary := value.Summary

	fields := map[string]any{
		"sha256": reference.SHA256, "type_vocabulary": value.TypeFields.Vocabulary,
		"type_provider": value.TypeFields.Provider, "source_sport": value.TypeFields.Sport,
		"source_subsport": value.TypeFields.Subsport, "provider_sport_type": value.TypeFields.SportType,
		"provider_legacy_type": value.TypeFields.LegacyType, "provider_trainer": value.TypeFields.Trainer,
		"title": summary.Title, "lap_count": len(value.Laps), "session_count": len(value.Sessions),
		"started_at": timestamp.Microseconds(summary.StartedAt), "started_at_ns": timestamp.Nanoseconds(summary.StartedAt),
		"ended_at": timestamp.Microseconds(summary.EndedAt), "ended_at_ns": timestamp.Nanoseconds(summary.EndedAt),
		"utc_offset_seconds": summary.UTCOffsetSeconds, "timezone": summary.Timezone,
		"location_name": summary.LocationName, "location_source": summary.LocationSource,
		"sport": summary.Sport, "indoor": summary.Context.Indoor, "virtual": summary.Context.Virtual,
		"outdoor": summary.Context.Outdoor, "assisted": summary.Assisted,
		"energy_j": summary.Metrics.Energy, "energy_source": provenance(summary.Metrics, "energy"),
		"distance_m": summary.Metrics.Distance, "distance_source": provenance(summary.Metrics, "distance"),
		"elapsed_seconds": summary.Metrics.Elapsed, "elapsed_source": provenance(summary.Metrics, "elapsed"),
		"timer_seconds": summary.Metrics.Timer, "timer_source": provenance(summary.Metrics, "timer"),
		"moving_seconds": summary.Metrics.Moving, "moving_source": provenance(summary.Metrics, "moving"),
		"ascent_m": summary.Metrics.Ascent, "ascent_source": provenance(summary.Metrics, "ascent"),
		"descent_m": summary.Metrics.Descent, "descent_source": provenance(summary.Metrics, "descent"),
		"average_speed_mps": summary.Metrics.AverageSpeed,
		"average_speed_source": provenance(summary.Metrics,
			"average_speed"),

		"max_speed_mps": summary.Metrics.MaxSpeed, "max_speed_source": provenance(summary.Metrics, "max_speed"),
		"average_heart_rate_bpm": summary.Metrics.AverageHeartRate,
		"average_heart_rate_source": provenance(summary.Metrics,
			"average_heart_rate"),

		"max_heart_rate_bpm": summary.Metrics.MaxHeartRate,
		"max_heart_rate_source": provenance(summary.Metrics,
			"max_heart_rate"),

		"average_cadence_rpm": summary.Metrics.AverageCadence,
		"average_cadence_source": provenance(summary.Metrics,
			"average_cadence"),

		"max_cadence_rpm": summary.Metrics.MaxCadence, "max_cadence_source": provenance(summary.Metrics, "max_cadence"),
		"average_power_w": summary.Metrics.AveragePower,
		"average_power_source": provenance(summary.Metrics,
			"average_power"),

		"max_power_w": summary.Metrics.MaxPower, "max_power_source": provenance(summary.Metrics, "max_power"),
	}
	maps.Copy(fields, timingFields(value.Timing))

	return fields
}

// Summary reconstructs the parsed summary from the recording's typed columns.
// It loads no samples, laps, events or route geometry. The activity repository
// applies the selected public sport, user edits and resolved place afterward.
func Summary(row *ent.Recording) activity.Summary {
	result := activity.Summary{
		Title: row.Title, StartedAt: timestamp.RestoreTime(row.StartedAt, row.StartedAtNs),
		EndedAt: timestamp.RestoreTime(row.EndedAt, row.EndedAtNs), UTCOffsetSeconds: row.UtcOffsetSeconds,
		Timezone: row.Timezone, LocationName: row.LocationName, LocationSource: row.LocationSource,
		Sport: row.Sport, Assisted: row.Assisted,
		Context: activity.Context{Indoor: row.Indoor, Virtual: row.Virtual, Outdoor: row.Outdoor},
		Metrics: activity.Metrics{
			Energy:           row.EnergyJ,
			AverageSpeed:     row.AverageSpeedMps,
			MaxSpeed:         row.MaxSpeedMps,
			AverageHeartRate: row.AverageHeartRateBpm,
			MaxHeartRate:     row.MaxHeartRateBpm,
			AverageCadence:   row.AverageCadenceRpm,
			MaxCadence:       row.MaxCadenceRpm,
			AveragePower:     row.AveragePowerW,
			MaxPower:         row.MaxPowerW,
			Distance:         row.DistanceM,
			Elapsed:          row.ElapsedSeconds,
			Timer:            row.TimerSeconds,
			Moving:           row.MovingSeconds,
			Ascent:           row.AscentM,
			Descent:          row.DescentM,
			Provenance:       map[string]string{},
		},
	}

	for name, source := range map[string]*string{
		"energy":             row.EnergySource,
		"average_speed":      row.AverageSpeedSource,
		"max_speed":          row.MaxSpeedSource,
		"average_heart_rate": row.AverageHeartRateSource,
		"max_heart_rate":     row.MaxHeartRateSource,
		"average_cadence":    row.AverageCadenceSource,
		"max_cadence":        row.MaxCadenceSource,
		"average_power":      row.AveragePowerSource,
		"max_power":          row.MaxPowerSource,
		"distance":           row.DistanceSource,
		"elapsed":            row.ElapsedSource,
		"timer":              row.TimerSource,
		"moving":             row.MovingSource,
		"ascent":             row.AscentSource,
		"descent":            row.DescentSource,
	} {
		if source != nil {
			result.Metrics.Provenance[name] = *source
		}
	}

	return result
}

// fromHeader restores the source context and parsed summary needed by
// SaveActivity and location resolution. Child slices remain empty; Read loads
// them separately when a complete recording is required.
func fromHeader(row *ent.Recording) activity.Recording {
	var metadata *activity.ObjectReference

	if row.MetadataURI != nil && row.MetadataSha256 != nil {
		metadata = &activity.ObjectReference{URI: *row.MetadataURI, SHA256: *row.MetadataSha256}
	}

	return activity.Recording{
		SnapshotID: sourceSnapshotID(row),
		Source: activity.Source{
			UserID: row.UserPid, RawActivity: row.SourceURI,
			Source: row.Source, SourceID: row.SourceID,
			SHA256: row.SourceSha256, OriginalFilename: row.OriginalFilename, Metadata: metadata,
		},

		Kind: row.Kind,
		TypeFields: activity.TypeFields{
			Vocabulary: row.TypeVocabulary, Provider: row.TypeProvider,
			Sport: row.SourceSport, Subsport: row.SourceSubsport, SportType: row.ProviderSportType,
			LegacyType: row.ProviderLegacyType, Trainer: row.ProviderTrainer,
		},

		Summary: Summary(row), Timing: timingFromHeader(row),
	}
}

func sourceSnapshotID(row *ent.Recording) uuid.UUID {
	if row.ID == initialRecordingID(row.UserPid, row.SourceSha256) {
		return uuid.Nil
	}

	return row.ID
}
