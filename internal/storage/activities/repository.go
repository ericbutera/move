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
	existing, err := repository.File(ctx, activityFile.UserID, activityFile.ID)
	if err == nil {
		if existing != activityFile {
			return activities.ErrInvalidActivityFile
		}

		return nil
	}

	if !errors.Is(err, activities.ErrNotFound) {
		return err
	}

	err = repository.client.ActivityFile.Retain(ctx, activityFile)
	if ent.IsConstraintError(err) {
		saved, lookupErr := repository.File(ctx, activityFile.UserID, activityFile.ID)
		if lookupErr == nil && saved == activityFile {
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
		ID: row.ID, UserID: row.UserPid, Filename: row.Filename,
		SHA256: row.Sha256, Size: row.Size, ObjectKey: row.ObjectKey,
	}, nil
}

func (repository *Repository) Result(ctx context.Context, userID, id uuid.UUID) (activities.Result, error) {
	row, err := repository.Import(ctx, userID, id)

	return row.Result, err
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

// Serialize publication for one user so independent duplicate attempts cannot both win.
func (repository *Repository) importActivity(
	ctx context.Context, command activities.Command, metadata activities.Metadata,
) (activities.Result, error) {
	if err := repository.client.User.LockActivityUser(ctx, command.UserID); err != nil {
		return activities.Result{}, err
	}

	saved, err := repository.Import(ctx, command.UserID, command.ID)
	if err != nil && !errors.Is(err, activities.ErrNotFound) {
		return activities.Result{}, err
	}

	if err == nil {
		if saved.FileID != command.FileID {
			return activities.Result{}, activities.ErrInvalidActivityFile
		}

		if saved.Status == activities.Imported || saved.Status == activities.Ignored {
			return saved.Result, nil
		}
	}

	activityFile, err := repository.File(ctx, command.UserID, command.FileID)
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
