package activities

import (
	"context"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
	activityrow "github.com/ericbutera/move/internal/storage/ent/activity"
	"github.com/ericbutera/move/internal/storage/ent/user"
	"github.com/google/uuid"
)

func (repository *Repository) UserReprocessCount(ctx context.Context, owner uuid.UUID, before time.Time) (int, error) {
	exists, err := repository.client.User.Query().Where(user.PidEQ(owner)).Exist(ctx)
	if err != nil {
		return 0, err
	}

	if !exists {
		return 0, activity.ErrNotFound
	}

	return repository.userReprocessQuery(owner, before).Count(ctx)
}

func (repository *Repository) UserReprocessPage(ctx context.Context, scope activity.UserReprocessScope,
	after uuid.UUID,
) ([]activity.Reference, error) {
	if scope.UserID == uuid.Nil || scope.Before.IsZero() {
		return nil, activity.ErrInvalidReference
	}

	rows, err := repository.userReprocessQuery(scope.UserID, scope.Before).
		Where(activityrow.IDGT(after)).Order(ent.Asc(activityrow.FieldID)).Limit(25).All(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]activity.Reference, 0, len(rows))
	for _, row := range rows {
		result = append(result, selectedReference(row))
	}

	return result, nil
}

func (repository *Repository) userReprocessQuery(owner uuid.UUID, before time.Time) *ent.ActivityQuery {
	return repository.client.Activity.Query().Where(activityrow.UserPidEQ(owner),
		activityrow.CreatedAtLTE(before), activityrow.DeletedAtIsNil())
}
