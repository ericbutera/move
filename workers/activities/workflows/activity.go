package workflows

import (
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activities"
	"go.temporal.io/sdk/workflow"
)

const ProcessActivityWorkflowName = activities.WorkflowName

// ProcessActivity extracts and saves metadata for one retained activity, returning its import or duplicate decision.
func ProcessActivity(ctx workflow.Context, input activities.ImportInput) (result activities.Result, err error) {
	command := input.Command

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute, ScheduleToCloseTimeout: 24 * time.Hour,
	})

	// Older executions have no attempt row or failure-saving step.
	tracked := workflow.GetVersion(ctx, "saved-import-failures", workflow.DefaultVersion, 1) != workflow.DefaultVersion
	defer func() {
		if err != nil && tracked {
			detached, _ := workflow.NewDisconnectedContext(ctx)
			failure := activities.ImportFailure{Command: command, Message: "Processing failed; retry the retained activity."}
			err = errors.Join(err, workflow.ExecuteActivity(detached, activities.FailImportActivity, failure).Get(detached, nil))
		}
	}()

	var fileInput any = command
	if input.File != nil {
		fileInput = input
	}

	var metadata activities.Metadata
	if err = workflow.ExecuteActivity(
		ctx, activities.ExtractMetadataActivity, fileInput,
	).Get(ctx, &metadata); err != nil {
		return activities.Result{}, err
	}

	save := activities.SaveActivityInput{Command: command, Metadata: metadata}
	if err = workflow.ExecuteActivity(ctx, activities.SaveActivityName, save).Get(ctx, &result); err != nil {
		return activities.Result{}, err
	}

	return result, nil
}
