// Package activities stores immutable activity files, saved metadata and import decisions.
package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

type Repository struct{ client *ent.Client }

func NewRepository(client *ent.Client) *Repository { return &Repository{client: client} }

func (repository *Repository) Retain(ctx context.Context, activityFile activities.ActivityFile) error {
	existing, err := repository.File(ctx, activityFile.OwnerID, activityFile.ID)
	if err == nil {
		if existing != activityFile {
			return activities.ErrInvalidActivityFile
		}

		return nil
	}

	if !errors.Is(err, activities.ErrNotFound) {
		return err
	}

	err = repository.client.ActivitySource.Retain(ctx, activityFile)
	if ent.IsConstraintError(err) {
		saved, lookupErr := repository.File(ctx, activityFile.OwnerID, activityFile.ID)
		if lookupErr == nil && saved == activityFile {
			return nil
		}
	}

	return err
}

func (repository *Repository) File(ctx context.Context, ownerID, id uuid.UUID) (activities.ActivityFile, error) {
	row, err := repository.client.ActivitySource.FindForOwner(ctx, ownerID, id)
	if ent.IsNotFound(err) {
		return activities.ActivityFile{}, activities.ErrNotFound
	}

	if err != nil {
		return activities.ActivityFile{}, err
	}

	return activities.ActivityFile{
		ID: row.ID, OwnerID: row.OwnerPid, Filename: row.Filename,
		SHA256: row.Sha256, Size: row.Size, ObjectKey: row.ObjectKey,
	}, nil
}

func (repository *Repository) Result(ctx context.Context, ownerID, id uuid.UUID) (activities.Result, error) {
	row, err := repository.client.ActivityImport.FindForOwner(ctx, ownerID, id)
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
		Status: row.Status, ActivityID: row.ActivityID, Duplicates: row.Duplicates,
	}
}

func (repository *Repository) SaveActivity(
	ctx context.Context, command activities.Command, metadata activities.Metadata,
) (activities.Result, error) {
	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return activities.Result{}, err
	}

	out, err := NewRepository(tx.Client()).importActivity(ctx, command, metadata)
	if err != nil {
		return out, errors.Join(err, tx.Rollback())
	}

	return out, tx.Commit()
}

// Serialize publication for one owner so independent duplicate attempts cannot both win.
func (repository *Repository) importActivity(
	ctx context.Context, command activities.Command, metadata activities.Metadata,
) (activities.Result, error) {
	if err := repository.client.User.LockActivityOwner(ctx, command.OwnerID); err != nil {
		return activities.Result{}, err
	}

	result, err := repository.Result(ctx, command.OwnerID, command.ID)
	if !errors.Is(err, activities.ErrNotFound) {
		return result, err
	}

	activityFile, err := repository.File(ctx, command.OwnerID, command.FileID)
	if err != nil {
		return activities.Result{}, err
	}

	duplicates, err := repository.findDuplicates(ctx, activityFile, metadata)
	if err != nil {
		return activities.Result{}, err
	}

	return repository.saveDecision(ctx, command, metadata, duplicates)
}

func (repository *Repository) saveDecision(
	ctx context.Context, command activities.Command, metadata activities.Metadata, duplicates []activities.Duplicate,
) (activities.Result, error) {
	input := activities.SaveActivityInput{Command: command, Metadata: metadata}

	out := activities.DecideImport(command, duplicates)
	if out.Status == activities.Imported {
		err := repository.client.Activity.SaveMetadata(ctx, input)
		if err != nil {
			return out, err
		}
	}

	err := repository.client.ActivityImport.SaveOutcome(ctx, input, out)

	return out, err
}
