package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const (
	SegmentRebuildWorkflow = "segments.rebuild"
	MatchActivitySegments  = "activity.match-segments"
	ListSegmentActivities  = "segments.list-activities"
)

// SegmentRebuild matches a bounded page, then continues with compact references.
// ActivityImport matches after selection, covering rides published during this scan.
func SegmentRebuild(ctx workflow.Context, owner, after uuid.UUID) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	var references []activity.Reference
	if err := workflow.ExecuteActivity(ctx, ListSegmentActivities, owner, after).Get(ctx, &references); err != nil {
		return err
	}

	for _, reference := range references {
		if err := workflow.ExecuteActivity(ctx, MatchActivitySegments, reference).Get(ctx, nil); err != nil {
			return err
		}

		after = reference.ID
	}

	if len(references) == 25 {
		return workflow.NewContinueAsNewError(ctx, SegmentRebuild, owner, after)
	}

	return nil
}
