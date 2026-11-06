package activities

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent/activityachievement"
	"github.com/google/uuid"
)

// ClearAchievementSummaries invalidates only the explicitly selected owner's derived highlights.
func (repository *Repository) ClearAchievementSummaries(ctx context.Context, owner uuid.UUID) error {
	if owner == uuid.Nil {
		return activity.ErrInvalidReference
	}

	_, err := repository.client.ActivityAchievement.Delete().Where(activityachievement.UserPidEQ(owner)).Exec(ctx)

	return err
}
