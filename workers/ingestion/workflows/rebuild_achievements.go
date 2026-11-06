package workflows

import (
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	RebuildUserAchievementsWorkflow = "achievements.rebuild-user"
	RebuildEarnedAchievements       = "segments.rebuild-earned-achievements"
	ClearUserAchievementHighlights  = "activity.clear-user-achievement-highlights"
)

// RebuildUserAchievements is an explicit owner-scoped repair, separate from normal imports.
func RebuildUserAchievements(ctx workflow.Context, owner, after uuid.UUID) error {
	if owner == uuid.Nil {
		return temporal.NewNonRetryableApplicationError("user ID is required", "InvalidUser", nil)
	}

	ctx = analysisOptions(ctx)

	var ids []uuid.UUID
	if err := workflow.ExecuteActivity(ctx, ListSegmentDefinitions, owner, after).Get(ctx, &ids); err != nil {
		return err
	}

	for _, id := range ids {
		if err := workflow.ExecuteActivity(ctx, RebuildEarnedAchievements, owner, id).Get(ctx, nil); err != nil {
			return err
		}

		after = id
	}

	if len(ids) == 25 {
		return workflow.NewContinueAsNewError(ctx, RebuildUserAchievementsWorkflow, owner, after)
	}

	if err := workflow.ExecuteActivity(ctx, ClearUserAchievementHighlights, owner).Get(ctx, nil); err != nil {
		return err
	}

	return refreshActivityAchievements(ctx, owner)
}
