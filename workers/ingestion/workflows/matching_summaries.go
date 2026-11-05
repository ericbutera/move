package workflows

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

const (
	CreateMatchingSummaries          = "activity.create-matching-summaries"
	RefreshMatchingSummariesWorkflow = "activity.refresh-matching-summaries"
)

// RefreshMatchingSummaries republishes saved readiness after definition deletion.
// Normal imports publish only their own recording at the matching/playback stages.
func RefreshMatchingSummaries(ctx workflow.Context, owner, after uuid.UUID) error {
	ctx = analysisOptions(ctx)

	var references []activity.Reference
	if err := workflow.ExecuteActivity(ctx, ListSegmentActivities, owner, after).Get(ctx, &references); err != nil {
		return err
	}

	if len(references) == 0 {
		return nil
	}

	if err := workflow.ExecuteActivity(ctx, CreateMatchingSummaries, references).Get(ctx, nil); err != nil {
		return err
	}

	if len(references) == 25 {
		return workflow.NewContinueAsNewError(ctx, RefreshMatchingSummariesWorkflow, owner, references[24].ID)
	}

	return nil
}

func publishMatchingSummary(ctx workflow.Context, reference activity.Reference) error {
	return workflow.ExecuteActivity(ctx, CreateMatchingSummaries, []activity.Reference{reference}).Get(ctx, nil)
}
