// Package activities persists owner-scoped activity summaries through Ent.
package activities

import (
	"context"
	stdsql "database/sql"
	"errors"

	"entgo.io/ent/dialect/sql"
	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	recordingrow "github.com/ericbutera/move/internal/storage/ent/recording"
	"github.com/ericbutera/move/internal/storage/fitness"
	"github.com/ericbutera/move/internal/storage/heatmaps"
	"github.com/ericbutera/move/internal/storage/recordings"
	"github.com/google/uuid"
)

type Repository struct{ client *ent.Client }

func NewRepository(client *ent.Client) *Repository { return &Repository{client: client} }

// Save selects the completed recording once and preserves user edits on retries.
func (repository *Repository) Save(ctx context.Context,
	value activity.Recording, reference activity.Reference,
) error {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := saveSelection(ctx, tx.Client(), value, reference); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	if err := heatmaps.InitializeContribution(ctx, tx.Client(), reference); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func saveSelection(ctx context.Context,
	client *ent.Client, value activity.Recording, reference activity.Reference,
) error {
	source := value.Source

	header, err := client.Recording.Query().Where(
		recordingrow.IDEQ(reference.RecordingID), recordingrow.UserPidEQ(source.UserID),
		recordingrow.SourceSha256EQ(source.SHA256), recordingrow.SourceURIEQ(source.RawActivity),
		recordingrow.Sha256EQ(reference.SHA256), recordingrow.StageEQ(activity.RecordingComplete)).Only(ctx)
	if ent.IsNotFound(err) {
		return activity.ErrInvalidReference
	}

	if err != nil {
		return err
	}

	if reference.ID != source.ActivityID() || reference.UserID != source.UserID {
		return activity.ErrInvalidReference
	}

	if source.SourceID != "" {
		return selectSourceRecording(ctx, client, value, reference)
	}

	err = client.Activity.Create().
		SetID(reference.ID).SetUserPid(source.UserID).SetSha256(source.SHA256).
		SetSource(source.SourceName()).SetSourceID(source.SourceID).
		SetRecordingID(reference.RecordingID).SetRecordingSha256(reference.SHA256).SetSport(header.Sport).
		SetNillableStartedAt(header.StartedAt).
		OnConflict(sql.ConflictColumns(activityrow.FieldUserPid, activityrow.FieldSha256)).DoNothing().Exec(ctx)
	if errors.Is(err, stdsql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	return fitness.InvalidateActivity(ctx, client, source.UserID, reference.ID)
}

// Resolve applies enrichment only to the exact selected recording and checksum.
func (repository *Repository) Resolve(ctx context.Context, reference activity.Reference, name, source string) error {
	_, err := repository.client.Activity.Update().Where(
		activityrow.IDEQ(reference.ID), activityrow.UserPidEQ(reference.UserID), activityrow.DeletedAtIsNil(),
		activityrow.RecordingIDEQ(reference.RecordingID), activityrow.RecordingSha256EQ(reference.SHA256),
	).SetResolvedLocationName(name).SetResolvedLocationSource(source).Save(ctx)

	return err
}

func (repository *Repository) Detail(ctx context.Context, owner, id uuid.UUID) (models.ActivityDetails, error) {
	row, err := repository.ownedQuery(owner, id).WithRecording().Only(ctx)
	if ent.IsNotFound(err) {
		return models.ActivityDetails{}, activity.ErrNotFound
	}

	if err != nil {
		return models.ActivityDetails{}, err
	}

	result := []activity.Saved{saved(row)}
	if err := repository.addRouteAvailability(ctx, result); err != nil {
		return models.ActivityDetails{}, err
	}

	if err := repository.addLoads(ctx, result, []activity.Reference{selectedReference(row)}); err != nil {
		return models.ActivityDetails{}, err
	}

	if err := repository.addHighlights(ctx, result, []activity.Reference{selectedReference(row)}); err != nil {
		return models.ActivityDetails{}, err
	}

	return models.ActivityDetails{
		Saved: result[0], ActivityType: row.ActivityType, Description: row.Description,
		PrivateNotes: row.PrivateNotes, GearName: row.GearName,
	}, nil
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

// Get supplies saved summary data to ingestion without the HTTP detail envelope.
func (repository *Repository) Get(ctx context.Context, owner, id uuid.UUID) (activity.Saved, error) {
	details, err := repository.Detail(ctx, owner, id)

	return details.Saved, err
}
