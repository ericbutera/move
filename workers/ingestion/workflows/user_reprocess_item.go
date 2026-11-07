package workflows

import (
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"go.temporal.io/sdk/workflow"
)

// ReprocessUserActivity reuses the replacement pipeline and waits for every output; the account parent finalizes.
func ReprocessUserActivity(ctx workflow.Context, replacement activity.Replacement) error {
	ctx = analysisOptions(ctx)

	reference, err := replacementOutputs(ctx, replacement)
	if err != nil {
		return err
	}

	presentation := workflow.ExecuteChildWorkflow(ctx, EnrichWorkflow, replacement.Source, reference)
	factsErr := analyzeActivityFacts(ctx, reference)

	return errors.Join(factsErr, presentation.Get(ctx, nil))
}
