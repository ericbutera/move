package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activities"
	"gocloud.dev/gcerrors"
)

// FailImport records the error and removes bytes no current or successful import needs.
func (repository *Repository) FailImport(ctx context.Context, failure activities.ImportFailure) error {
	if err := repository.client.ActivityImport.SaveFailure(ctx, failure); err != nil {
		return err
	}

	command := failure.Command

	needed, err := repository.client.ActivityImport.NeedsActivityFile(ctx, command.UserID, command.ActivityFileID)
	if err != nil || needed {
		return err
	}

	file, err := repository.ActivityFile(ctx, command.UserID, command.ActivityFileID)
	if err != nil {
		return err
	}

	err = repository.bucket.Delete(ctx, file.ObjectKey)
	if gcerrors.Code(err) == gcerrors.NotFound {
		return nil
	}

	return err
}
