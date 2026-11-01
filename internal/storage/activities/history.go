package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

func (repository *Repository) CreateImport(ctx context.Context, command activities.Command) error {
	err := repository.client.ActivityImport.CreateAttempt(ctx, command)
	if ent.IsConstraintError(err) {
		saved, lookupErr := repository.Import(ctx, command.UserID, command.ID)
		if lookupErr == nil && saved.Command == command {
			return nil
		}

		return errors.Join(err, lookupErr)
	}

	return err
}

func (repository *Repository) FailImport(ctx context.Context, failure activities.ImportFailure) error {
	return repository.client.ActivityImport.SaveFailure(ctx, failure)
}

func (repository *Repository) Import(ctx context.Context, userID, id uuid.UUID) (activities.ActivityImport, error) {
	row, err := repository.client.ActivityImport.FindForUser(ctx, userID, id)
	if ent.IsNotFound(err) {
		return activities.ActivityImport{}, activities.ErrNotFound
	}

	if err != nil {
		return activities.ActivityImport{}, err
	}

	return importRecord(row), nil
}

func (repository *Repository) CountImports(ctx context.Context, userID uuid.UUID) (int, error) {
	return repository.client.ActivityImport.CountForUser(ctx, userID)
}

func (repository *Repository) ListImports(
	ctx context.Context, userID uuid.UUID, params pagination.Params,
) ([]activities.ActivityImport, error) {
	rows, err := repository.client.ActivityImport.ListForUser(ctx, userID, params)
	if err != nil {
		return nil, err
	}

	imports := make([]activities.ActivityImport, 0, len(rows))

	for _, row := range rows {
		imports = append(imports, importRecord(row))
	}

	return imports, nil
}

func importRecord(row *ent.ActivityImport) activities.ActivityImport {
	command := activities.Command{ID: row.ID, UserID: row.UserPid, ActivityFileID: row.ActivityFileID}

	return activities.ActivityImport{
		Command: command,
		Result:  result(row), Filename: row.Edges.ActivityFile.Filename, Error: row.Error, CreatedAt: row.CreatedAt,
	}
}
