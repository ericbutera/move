package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/google/uuid"
)

// SelectedPage bounds selected history scans by stable activity IDs.
func (repository *Repository) SelectedPage(ctx context.Context, owner, after uuid.UUID) ([]activity.Reference, error) {
	const selectedPageSize = 25

	rows, err := repository.client.Activity.Query().Where(
		activityrow.UserPidEQ(owner), activityrow.IDGT(after), activityrow.DeletedAtIsNil(),
	).Order(ent.Asc(activityrow.FieldID)).Limit(selectedPageSize).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]activity.Reference, 0, len(rows))

	for _, row := range rows {
		result = append(result, selectedReference(row))
	}

	return result, nil
}

func selectedReference(row *ent.Activity) activity.Reference {
	return activity.Reference{UserID: row.UserPid, ID: row.ID, RecordingID: row.RecordingID, SHA256: row.RecordingSha256}
}
