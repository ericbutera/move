package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/google/uuid"
)

func (repository *Repository) ownedQuery(owner, id uuid.UUID) *ent.ActivityQuery {
	return repository.client.Activity.Query().Where(
		activityrow.IDEQ(id), activityrow.UserPidEQ(owner), activityrow.DeletedAtIsNil(),
	)
}

// SelectedRecording resolves access once without loading the summary or route availability.
func (repository *Repository) SelectedRecording(ctx context.Context, owner, id uuid.UUID) (uuid.UUID, error) {
	row, err := repository.ownedQuery(owner, id).Select(activityrow.FieldRecordingID).Only(ctx)
	if ent.IsNotFound(err) {
		return uuid.Nil, activity.ErrNotFound
	}

	if err != nil {
		return uuid.Nil, err
	}

	return row.RecordingID, nil
}
