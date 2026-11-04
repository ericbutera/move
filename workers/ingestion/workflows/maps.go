package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const RebuildMapsWorkflow = "maps.rebuild"

// RebuildMaps pages selected references and reuses the ordinary map Activities.
func RebuildMaps(ctx workflow.Context, owner, after uuid.UUID) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	var references []activity.Reference
	if err := workflow.ExecuteActivity(ctx, ListSegmentActivities, owner, after).Get(ctx, &references); err != nil {
		return err
	}

	for _, reference := range references {
		if err := workflow.ExecuteActivity(ctx, CreateHeatmapContribution, reference).Get(ctx, nil); err != nil {
			return err
		}

		if err := workflow.ExecuteActivity(ctx, CreatePreviewImage, reference).Get(ctx, nil); err != nil {
			return err
		}

		after = reference.ID
	}

	if len(references) == 25 {
		return workflow.NewContinueAsNewError(ctx, RebuildMaps, owner, after)
	}

	return nil
}
