package workflows

import (
	"strconv"

	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	DailyWorkflow = "fitness.daily"
	TaskQueue     = "activity-ingestion"
)

// DailyFitness visits each owner once across bounded pages of one scheduled parent.
// A failed owner does not prevent the remaining owners from receiving their update.
func DailyFitness(ctx workflow.Context, after uuid.UUID, failed int) error {
	ctx = withOptions(ctx)

	var owners []uuid.UUID

	if err := workflow.ExecuteActivity(ctx, ListFitnessOwners, after).Get(ctx, &owners); err != nil {
		return err
	}

	for _, owner := range owners {
		child := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
			WorkflowID: workflow.GetInfo(ctx).WorkflowExecution.ID + "/owner/" + owner.String(),
		})

		if err := workflow.ExecuteChildWorkflow(child, UpdateWorkflow, owner, uuid.Nil).Get(ctx, nil); err != nil {
			failed++
		}

		after = owner
	}

	if len(owners) == PageSize {
		return workflow.NewContinueAsNewError(ctx, DailyFitness, after, failed)
	}

	if failed > 0 {
		return temporal.NewNonRetryableApplicationError(
			strconv.Itoa(failed)+" fitness owners failed", "FitnessDailyFailed", nil)
	}

	return nil
}
