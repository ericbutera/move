package workflows

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const (
	RefreshActivityAchievementsWorkflow = "activity.refresh-achievements"
	CreateActivityAchievements          = "activity.create-achievements"
)

// RefreshActivityAchievements runs once after segment publication, in bounded
// selected-history pages. It never matches or rebuilds fitness.
func RefreshActivityAchievements(ctx workflow.Context, owner, after uuid.UUID) error {
	ctx = analysisOptions(ctx)

	var references []activity.Reference
	if err := workflow.ExecuteActivity(ctx, ListSegmentActivities, owner, after).Get(ctx, &references); err != nil {
		return err
	}

	if len(references) == 0 {
		return nil
	}

	if err := workflow.ExecuteActivity(ctx, CreateActivityAchievements, references).Get(ctx, nil); err != nil {
		return err
	}

	if len(references) == 25 {
		return workflow.NewContinueAsNewError(ctx, RefreshActivityAchievementsWorkflow, owner, references[24].ID)
	}

	return nil
}

func refreshActivityAchievements(ctx workflow.Context, owner uuid.UUID) error {
	return workflow.ExecuteChildWorkflow(ctx, RefreshActivityAchievementsWorkflow, owner, uuid.Nil).Get(ctx, nil)
}
