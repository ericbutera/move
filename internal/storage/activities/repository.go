// Package activities persists owner-scoped activity summaries through Ent.
package activities

import (
	"context"
	stdsql "database/sql"
	"errors"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/google/uuid"
)

type Repository struct{ client *ent.Client }

func NewRepository(client *ent.Client) *Repository { return &Repository{client: client} }

// Save is idempotent. A late older parser cannot replace a newer output or any user edit.
func (repository *Repository) Save(ctx context.Context,
	recording activity.Recording,
	reference activity.Reference,
) error {
	source := recording.Source

	header, err := repository.client.Recording.Query().Where(
		recordingrow.IDEQ(reference.RecordingID), recordingrow.UserPidEQ(source.UserID),
		recordingrow.SourceSha256EQ(source.SHA256), recordingrow.SourceURIEQ(source.RawActivity),
		recordingrow.Sha256EQ(reference.SHA256), recordingrow.SchemaVersionEQ(reference.SchemaVersion),
		recordingrow.ParserVersionEQ(reference.ParserVersion), recordingrow.StageEQ(activity.RecordingComplete)).Only(ctx)
	if ent.IsNotFound(err) {
		return activity.ErrInvalidReference
	}

	if err != nil {
		return err
	}

	if reference.ID != activity.ID(source.UserID, source.SHA256) || reference.UserID != source.UserID {
		return activity.ErrInvalidReference
	}

	err = repository.client.Activity.Create().
		SetID(reference.ID).SetUserPid(source.UserID).SetSha256(source.SHA256).SetSourceURI(source.RawActivity).
		SetOriginalFilename(source.OriginalFilename).
		SetRecordingID(reference.RecordingID).
		SetRecordingSha256(reference.SHA256).
		SetSchemaVersion(reference.SchemaVersion).SetParserVersion(reference.ParserVersion).SetSport(header.Sport).
		SetNillableStartedAt(header.StartedAt).
		OnConflict(sql.ConflictColumns(activityrow.FieldUserPid, activityrow.FieldSha256),
			sql.UpdateWhere(sql.Or(sql.LT(sql.Table(activityrow.Table).
				C(activityrow.FieldParserVersion),
				reference.ParserVersion),

				sql.And(sql.EQ(sql.Table(activityrow.Table).
					C(activityrow.FieldParserVersion),
					reference.ParserVersion),
					sql.LT(sql.Table(activityrow.Table).
						C(activityrow.FieldSchemaVersion),
						reference.SchemaVersion))))).
		Update(func(update *ent.ActivityUpsert) {
			update.SetRecordingID(reference.RecordingID).SetRecordingSha256(reference.SHA256).
				SetParserVersion(reference.ParserVersion).
				SetSchemaVersion(reference.SchemaVersion).SetSport(header.Sport)

			if header.StartedAt == nil {
				update.ClearStartedAt()
			} else {
				update.SetStartedAt(*header.StartedAt)
			}

			update.ClearResolvedLocationName().ClearResolvedLocationSource()
		}).Exec(ctx)
	if errors.Is(err, stdsql.ErrNoRows) {
		// INSERT RETURNING has no row when the version guard intentionally preserves the current output.
		return nil
	}

	return err
}

// Resolve applies enrichment only to the exact current output; late geocoding cannot replace a new version.
func (repository *Repository) Resolve(ctx context.Context, reference activity.Reference, name, source string) error {
	_, err := repository.client.Activity.Update().Where(
		activityrow.IDEQ(reference.ID), activityrow.UserPidEQ(reference.UserID),
		activityrow.RecordingIDEQ(reference.RecordingID), activityrow.RecordingSha256EQ(reference.SHA256),
		activityrow.ParserVersionEQ(reference.ParserVersion), activityrow.SchemaVersionEQ(reference.SchemaVersion),
	).SetResolvedLocationName(name).SetResolvedLocationSource(source).Save(ctx)

	return err
}

func (repository *Repository) Get(ctx context.Context, owner, id uuid.UUID) (activity.Saved, error) {
	row, err := repository.client.Activity.Query().
		Where(activityrow.IDEQ(id), activityrow.UserPidEQ(owner)).WithRecording().Only(ctx)
	if ent.IsNotFound(err) {
		return activity.Saved{}, activity.ErrNotFound
	}

	if err != nil {
		return activity.Saved{}, err
	}

	result := activity.Page{Activities: []activity.Saved{saved(row)}}
	if err := repository.addRouteAvailability(ctx, &result); err != nil {
		return activity.Saved{}, err
	}

	return result.Activities[0], nil
}

func saved(row *ent.Activity) activity.Saved {
	summary := recordings.Summary(row.Edges.Recording)

	summary.Sport = row.Sport
	if row.EditedTitle != nil {
		summary.Title = *row.EditedTitle
	}

	if summary.LocationName == nil {
		summary.LocationName, summary.LocationSource = row.ResolvedLocationName, row.ResolvedLocationSource
	}

	if row.EditedLocationName != nil {
		summary.LocationName = row.EditedLocationName
		source := "user"
		summary.LocationSource = &source
	}

	return activity.Saved{ID: row.ID, Summary: summary}
}
