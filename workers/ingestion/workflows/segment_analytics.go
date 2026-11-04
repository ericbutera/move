package workflows

import (
	"time"

	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const RefreshSegmentsWorkflow = "segments.refresh-analytics"

// RefreshSegments recomputes surviving standings and earned history after deletion.
func RefreshSegments(ctx workflow.Context, owner, after uuid.UUID) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	var ids []uuid.UUID
	if err := workflow.ExecuteActivity(ctx, ListSegmentDefinitions, owner, after).Get(ctx, &ids); err != nil {
		return err
	}

	for _, id := range ids {
		if err := workflow.ExecuteActivity(ctx, CreateStandings, owner, id).Get(ctx, nil); err != nil {
			return err
		}

		if err := workflow.ExecuteActivity(ctx, CreateAchievements, owner, id).Get(ctx, nil); err != nil {
			return err
		}

		after = id
	}

	if len(ids) == 25 {
		return workflow.NewContinueAsNewError(ctx, RefreshSegments, owner, after)
	}

	return nil
}
