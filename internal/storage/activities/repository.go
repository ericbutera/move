// Package activities stores retained activity sources, saved metadata and import decisions.
package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	entactivityimport "github.com/ericbutera/move/internal/storage/ent/activityimport"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
)

type Repository struct{ client *ent.Client }

func NewRepository(client *ent.Client) *Repository { return &Repository{client: client} }

func (repository *Repository) Retain(ctx context.Context, source activities.ActivityFile) error {
	existing, err := repository.File(ctx, source.UserID, source.ID)
	if err == nil {
		if existing != source {
			return activities.ErrInvalidActivityFile
		}

		return nil
	}

	if !errors.Is(err, activities.ErrNotFound) {
		return err
	}

	err = repository.client.ActivityFile.Retain(ctx, source)
	if ent.IsConstraintError(err) {
		saved, lookupErr := repository.File(ctx, source.UserID, source.ID)
		if lookupErr == nil && saved == source {
			return nil
		}
	}

	return err
}

func (repository *Repository) File(ctx context.Context, userID, id uuid.UUID) (activities.ActivityFile, error) {
	row, err := repository.client.ActivityFile.FindForUser(ctx, userID, id)
	if ent.IsNotFound(err) {
		return activities.ActivityFile{}, activities.ErrNotFound
	}

	if err != nil {
		return activities.ActivityFile{}, err
	}

	return activities.ActivityFile{
		ID: row.ID, UserID: row.UserPid, Filename: row.Filename, SHA256: row.Sha256, Size: row.Size,
	}, nil
}

func (repository *Repository) Result(ctx context.Context, command activities.Command) (activities.Result, error) {
	row, err := repository.client.ActivityImport.Query().Where(
		entactivityimport.IDEQ(command.ID), entactivityimport.UserPidEQ(command.UserID),
	).Only(ctx)
	if ent.IsNotFound(err) {
		return activities.Result{}, activities.ErrNotFound
	}

	if err != nil {
		return activities.Result{}, err
	}

	return result(row), nil
}

func result(row *ent.ActivityImport) activities.Result {
	return activities.Result{
		ID: row.ID, UserID: row.UserPid, FileID: row.FileID, AllowDuplicates: row.AllowDuplicates,
		Status: row.Status, ActivityID: row.ActivityID, Duplicates: row.Duplicates,
	}
}

func (repository *Repository) SaveActivity(
	ctx context.Context, command activities.Command, metadata activities.Metadata,
) (out activities.Result, err error) {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return out, err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, tx.Rollback())
		}
	}()
	// An user-row lock makes duplicate detection and insertion atomic across concurrent files.
	if _, err = tx.User.Query().Where(user.PidEQ(command.UserID)).ForUpdate().Only(ctx); err != nil {
		return out, err
	}

	transactional := NewRepository(tx.Client())

	out, err = transactional.Result(ctx, command)
	if err == nil {
		if out.Command != command {
			return out, activities.ErrInvalidActivityFile
		}

		err = tx.Commit()

		return out, err
	}

	if !errors.Is(err, activities.ErrNotFound) {
		return out, err
	}

	source, err := transactional.File(ctx, command.UserID, command.FileID)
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
	ctx context.Context, command activities.Command, metadata activities.Metadata, duplicates []activities.Duplicate,
) (activities.Result, error) {
	out := activities.DecideImport(command, duplicates)
	if out.Status == activities.Imported {
		err := repository.client.Activity.Create().SetID(command.ID).SetUserPid(command.UserID).
			SetTitle(metadata.Title).SetStartAt(metadata.Start).SetLocation(metadata.Location).
			SetActivityType(string(metadata.Type)).Exec(ctx)
		if err != nil {
			return out, err
		}
	}

	_, err := repository.client.ActivityImport.Create().
		SetID(command.ID).SetUserPid(command.UserID).SetFileID(command.FileID).
		SetAllowDuplicates(command.AllowDuplicates).SetStatus(out.Status).SetNillableActivityID(out.ActivityID).
		SetMetadata(metadata).SetDuplicates(duplicates).SetStartAt(metadata.Start).SetEndAt(metadata.End).Save(ctx)

	return out, err
}
