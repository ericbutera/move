package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activities"
	"go.temporal.io/sdk/workflow"
)

const ProcessActivityWorkflowName = activities.WorkflowName

// ProcessActivity extracts and saves metadata for one retained activity, returning its import or duplicate decision.
func ProcessActivity(ctx workflow.Context, input activities.ImportInput) (activities.Result, error) {
	command := input.Command

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute, ScheduleToCloseTimeout: 24 * time.Hour,
	})

	var fileInput any = command
	if input.File != nil {
		fileInput = input
	}

	var metadata activities.Metadata
	if err := workflow.ExecuteActivity(
		ctx, activities.ExtractMetadataActivity, fileInput,
	).Get(ctx, &metadata); err != nil {
		return activities.Result{}, err
	}

	var result activities.Result

	save := activities.SaveActivityInput{Command: command, Metadata: metadata}
	if err := workflow.ExecuteActivity(ctx, activities.SaveActivityName, save).Get(ctx, &result); err != nil {
		return activities.Result{}, err
	}

	return result, nil
}
