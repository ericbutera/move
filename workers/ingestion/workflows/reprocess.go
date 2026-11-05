package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"go.temporal.io/sdk/workflow"
)

const (
	ReprocessWorkflow        = "activity.reprocess"
	CreateReplacementSamples = "activity.create-replacement-samples"
	SaveReplacementActivity  = "activity.save-replacement"
)

// ReprocessActivity reuses the ordinary named outputs, retaining the old selection
// until the replacement is complete. No source bytes cross workflow boundaries.
func ReprocessActivity(ctx workflow.Context, replacement activity.Replacement) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	reference, err := replacementOutputs(ctx, replacement)
	if err != nil {
		return err
	}

	return startAnalysis(ctx, RebuildAnalysisWorkflow, replacement.Source, reference)
}

func replacementOutputs(ctx workflow.Context, replacement activity.Replacement) (activity.Reference, error) {
	var id string
	if err := workflow.ExecuteActivity(ctx, CreateReplacementSamples, replacement).Get(ctx, &id); err != nil {
		return activity.Reference{}, err
	}

	if err := completeOutputs(ctx, replacement.Source, id); err != nil {
		return activity.Reference{}, err
	}

	var reference activity.Reference
	if err := workflow.ExecuteActivity(ctx, SaveReplacementActivity, replacement, id).Get(ctx, &reference); err != nil {
		return activity.Reference{}, err
	}

	return reference, nil
}
