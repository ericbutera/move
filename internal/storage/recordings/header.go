package recordings

import (
	"context"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
)

// createHeader stores the recording-level metadata: source reference, parsed
// title/timing/sport, totals and their origins, plus output hash and versions.
// This is one row in recordings per immutable parsed version. Publish writes
// its sample/lap/event rows and route geometry in the same transaction.
// The stable activity and its user edits live separately in activities.
func createHeader(ctx context.Context, client *ent.Client, value activity.Recording, reference activity.Reference,
) error {
	summary := value.Summary

	var metadataURI, metadataSHA *string
	if value.Source.Metadata != nil {
		metadataURI, metadataSHA = &value.Source.Metadata.URI, &value.Source.Metadata.SHA256
	}

	return client.Recording.Create().
		SetID(reference.RecordingID).SetUserPid(value.Source.UserID).
		SetSourceSha256(value.Source.SHA256).SetSourceURI(value.Source.RawActivity).
		SetOriginalFilename(value.Source.OriginalFilename).SetSha256(reference.SHA256).
		SetNillableMetadataURI(metadataURI).SetNillableMetadataSha256(metadataSHA).
		SetSchemaVersion(value.SchemaVersion).SetParserVersion(value.ParserVersion).SetKind(value.Kind).
		SetTypeVocabulary(value.TypeFields.Vocabulary).SetTypeProvider(value.TypeFields.Provider).
		SetSourceSport(value.TypeFields.Sport).SetSourceSubsport(value.TypeFields.Subsport).
		SetProviderSportType(value.TypeFields.SportType).SetProviderLegacyType(value.TypeFields.LegacyType).
		SetNillableProviderTrainer(value.TypeFields.Trainer).
		SetTitle(summary.Title).
		SetNillableStartedAt(microseconds(summary.StartedAt)).
		SetStartedAtNs(nanoseconds(summary.StartedAt)).
		SetNillableEndedAt(microseconds(summary.EndedAt)).SetEndedAtNs(nanoseconds(summary.EndedAt)).
		SetNillableUtcOffsetSeconds(summary.UTCOffsetSeconds).SetNillableTimezone(summary.Timezone).
		SetNillableLocationName(summary.LocationName).SetNillableLocationSource(summary.LocationSource).
		SetSport(summary.Sport).
		SetNillableIndoor(summary.Context.Indoor).SetNillableVirtual(summary.Context.Virtual).
		SetNillableOutdoor(summary.Context.Outdoor).SetNillableAssisted(summary.Assisted).
		SetNillableDistanceM(summary.Metrics.Distance).SetNillableDistanceSource(provenance(summary.Metrics, "distance")).
		SetNillableElapsedSeconds(summary.Metrics.Elapsed).SetNillableElapsedSource(provenance(summary.Metrics, "elapsed")).
		SetNillableTimerSeconds(summary.Metrics.Timer).SetNillableTimerSource(provenance(summary.Metrics, "timer")).
		SetNillableMovingSeconds(summary.Metrics.Moving).SetNillableMovingSource(provenance(summary.Metrics, "moving")).
		SetNillableAscentM(summary.Metrics.Ascent).SetNillableAscentSource(provenance(summary.Metrics, "ascent")).
		SetNillableDescentM(summary.Metrics.Descent).SetNillableDescentSource(provenance(summary.Metrics, "descent")).
		OnConflict(sql.ConflictColumns(recordingrow.FieldID)).DoNothing().Exec(ctx)
}

// Summary reconstructs the parsed summary from the recording's typed columns.
// It loads no samples, laps, events or route geometry. The activity repository
// applies the selected public sport, user edits and resolved place afterward.
func Summary(row *ent.Recording) activity.Summary {
	result := activity.Summary{
		Title: row.Title, StartedAt: restoreTime(row.StartedAt, row.StartedAtNs),
		EndedAt: restoreTime(row.EndedAt, row.EndedAtNs), UTCOffsetSeconds: row.UtcOffsetSeconds,
		Timezone: row.Timezone, LocationName: row.LocationName, LocationSource: row.LocationSource,
		Sport: row.Sport, Assisted: row.Assisted,
		Context: activity.Context{Indoor: row.Indoor, Virtual: row.Virtual, Outdoor: row.Outdoor},
		Metrics: activity.Metrics{
			Distance:   row.DistanceM,
			Elapsed:    row.ElapsedSeconds,
			Timer:      row.TimerSeconds,
			Moving:     row.MovingSeconds,
			Ascent:     row.AscentM,
			Descent:    row.DescentM,
			Provenance: map[string]string{},
		},
	}

	for name, source := range map[string]*string{
		"distance": row.DistanceSource,
		"elapsed":  row.ElapsedSource,
		"timer":    row.TimerSource,
		"moving":   row.MovingSource,
		"ascent":   row.AscentSource,
		"descent":  row.DescentSource,
	} {
		if source != nil {
			result.Metrics.Provenance[name] = *source
		}
	}

	return result
}

// fromHeader restores the source/version context and parsed summary needed by
// SaveActivity and location resolution. Child slices remain empty; Read loads
// them separately when a complete recording is required.
func fromHeader(row *ent.Recording) activity.Recording {
	var metadata *activity.ObjectReference
	if row.MetadataURI != nil && row.MetadataSha256 != nil {
		metadata = &activity.ObjectReference{URI: *row.MetadataURI, SHA256: *row.MetadataSha256}
	}

	return activity.Recording{
		Source: activity.Source{
			UserID: row.UserPid, RawActivity: row.SourceURI,
			SHA256: row.SourceSha256, OriginalFilename: row.OriginalFilename, Metadata: metadata,
		},

		SchemaVersion: row.SchemaVersion, ParserVersion: row.ParserVersion, Kind: row.Kind,
		TypeFields: activity.TypeFields{
			Vocabulary: row.TypeVocabulary, Provider: row.TypeProvider,
			Sport: row.SourceSport, Subsport: row.SourceSubsport, SportType: row.ProviderSportType,
			LegacyType: row.ProviderLegacyType, Trainer: row.ProviderTrainer,
		},

		Summary: Summary(row),
	}
}
