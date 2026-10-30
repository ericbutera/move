// Package imports stores retained source identities and transactional publication decisions.
package imports

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activitytypes"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/activity"
	entactivityimport "github.com/ericbutera/move/internal/storage/ent/activityimport"
	"github.com/ericbutera/move/internal/storage/ent/recordingsource"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
)

type Repository struct{ client *ent.Client }

func NewRepository(client *ent.Client) *Repository { return &Repository{client: client} }

func (repository *Repository) Retain(ctx context.Context, source importer.Source) error {
	existing, err := repository.Source(ctx, source.OwnerID, source.ID)
	if err == nil {
		if existing != source {
			return importer.ErrInvalidSource
		}

		return nil
	}

	if !errors.Is(err, importer.ErrNotFound) {
		return err
	}

	err = repository.client.RecordingSource.Create().SetID(source.ID).SetOwnerPid(source.OwnerID).
		SetFilename(source.Filename).SetSha256(source.SHA256).SetSize(source.Size).Exec(ctx)
	if ent.IsConstraintError(err) {
		saved, lookupErr := repository.Source(ctx, source.OwnerID, source.ID)
		if lookupErr == nil && saved == source {
			return nil
		}
	}

	return err
}

func (repository *Repository) Source(ctx context.Context, ownerID, id uuid.UUID) (importer.Source, error) {
	row, err := repository.client.RecordingSource.Query().Where(
		recordingsource.IDEQ(id), recordingsource.OwnerPidEQ(ownerID),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return importer.Source{}, importer.ErrNotFound
	}

	if err != nil {
		return importer.Source{}, err
	}

	return importer.Source{
		ID: row.ID, OwnerID: row.OwnerPid, Filename: row.Filename, SHA256: row.Sha256, Size: row.Size,
	}, nil
}

func (repository *Repository) Result(ctx context.Context, command importer.Command) (importer.Result, error) {
	row, err := repository.client.ActivityImport.Query().Where(
		entactivityimport.IDEQ(command.ID), entactivityimport.OwnerPidEQ(command.OwnerID),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return importer.Result{}, importer.ErrNotFound
	}

	if err != nil {
		return importer.Result{}, err
	}

	return result(row), nil
}

func result(row *ent.ActivityImport) importer.Result {
	return importer.Result{
		ID: row.ID, OwnerID: row.OwnerPid, SourceID: row.SourceID, AllowDuplicates: row.AllowDuplicates,
		Status: row.Status, ActivityID: row.ActivityID, Duplicates: row.Duplicates,
	}
}

func (repository *Repository) Publish(
	ctx context.Context, command importer.Command, metadata importer.Metadata,
) (out importer.Result, err error) {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return out, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, tx.Rollback())
		}
	}()
	// An owner-row lock makes duplicate detection and insertion atomic across concurrent files.
	if _, err = tx.User.Query().Where(user.PidEQ(command.OwnerID)).ForUpdate().Only(ctx); err != nil {
		return out, err
	}

	transactional := NewRepository(tx.Client())

	out, err = transactional.Result(ctx, command)
	if err == nil {
		if out.Command != command {
			return out, importer.ErrInvalidSource
		}

		err = tx.Commit()

		return out, err
	}

	if !errors.Is(err, importer.ErrNotFound) {
		return out, err
	}

	source, err := transactional.Source(ctx, command.OwnerID, command.SourceID)
	if err != nil {
		return out, err
	}

	duplicates, err := transactional.findDuplicates(ctx, source, metadata)
	if err != nil {
		return out, err
	}

	out, err = transactional.saveDecision(ctx, command, metadata, duplicates)
	if err != nil {
		return out, err
	}

	err = tx.Commit()

	return out, err
}

func (repository *Repository) saveDecision(
	ctx context.Context, command importer.Command, metadata importer.Metadata, duplicates []importer.Duplicate,
) (importer.Result, error) {
	out := importer.DecidePublication(command, duplicates)
	if out.Status == importer.Imported {
		err := repository.client.Activity.Create().SetID(command.ID).SetOwnerPid(command.OwnerID).
			SetTitle(metadata.Title).SetStartAt(metadata.Start).SetLocation(metadata.Location).
			SetActivityType(string(metadata.Type)).Exec(ctx)
		if err != nil {
			return out, err
		}
	}

	_, err := repository.client.ActivityImport.Create().
		SetID(command.ID).SetOwnerPid(command.OwnerID).SetSourceID(command.SourceID).
		SetAllowDuplicates(command.AllowDuplicates).SetStatus(out.Status).SetNillableActivityID(out.ActivityID).
		SetMetadata(metadata).SetDuplicates(duplicates).SetStartAt(metadata.Start).SetEndAt(metadata.End).Save(ctx)

	return out, err
}

func (repository *Repository) List(
	ctx context.Context, ownerID uuid.UUID, cursor importer.Cursor,
) ([]importer.Activity, error) {
	rows, err := repository.client.Activity.Query().Where(
		activity.OwnerPidEQ(ownerID),
		activity.Or(
			activity.StartAtLT(cursor.Start), activity.And(activity.StartAtEQ(cursor.Start), activity.IDLT(cursor.ID)),
		),
	).Order(ent.Desc(activity.FieldStartAt), ent.Desc(activity.FieldID)).Limit(50).All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]importer.Activity, 0, len(rows))
	for _, row := range rows {
		out = append(out, importer.Activity{
			ID: row.ID, Title: row.Title, Start: row.StartAt.UTC(),
			Location: row.Location, Type: activitytypes.Type(row.ActivityType),
		})
	}

	return out, nil
}
