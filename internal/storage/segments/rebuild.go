package segments

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/ent/predicate"
	"github.com/google/uuid"
)

func (repository *Repository) ActivityPage(ctx context.Context, owner, after uuid.UUID) ([]activity.Reference, error) {
	return repository.activityPage(ctx, after, activityrow.UserPidEQ(owner))
}

// MatchingActivityPage filters the selected history before the stable page limit.
// It never hydrates native samples for geographically remote recordings.
func (repository *Repository) MatchingActivityPage(ctx context.Context, id, after uuid.UUID) ([]activity.Reference, error) {
	points, err := ReadPoints(ctx, repository.client, id)
	if err != nil {
		return nil, err
	}

	if len(points) < 2 {
		return []activity.Reference{}, nil
	}

	return repository.activityPage(ctx, after, matchingCandidate(id, boundsFor(points)))
}

// GlobalActivityPage is reserved for matching a shared definition across riders.
func (repository *Repository) GlobalActivityPage(ctx context.Context, after uuid.UUID) ([]activity.Reference, error) {
	return repository.activityPage(ctx, after)
}

func (repository *Repository) activityPage(ctx context.Context, after uuid.UUID, scope ...predicate.Activity) ([]activity.Reference, error) {
	query := repository.client.Activity.Query().Where(activityrow.IDGT(after), activityrow.DeletedAtIsNil()).Where(scope...)

	rows, err := query.Order(ent.Asc(activityrow.FieldID)).Limit(25).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]activity.Reference, 0, len(rows))
	for _, row := range rows {
		result = append(result, activity.Reference{ID: row.ID, UserID: row.UserPid, RecordingID: row.RecordingID, SHA256: row.RecordingSha256})
	}

	return result, nil
}
