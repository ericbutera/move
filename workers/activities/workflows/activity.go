package workflows

import (
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activities"
	"go.temporal.io/sdk/workflow"
)

const ProcessActivityWorkflowName = activities.WorkflowName

// ProcessActivity parses an ActivityFile and saves its activity or duplicate decision.
func ProcessActivity(ctx workflow.Context, input activities.ImportInput) (result activities.Result, err error) {
	command := input.Command

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute, ScheduleToCloseTimeout: 24 * time.Hour,
	})

	defer func() {
		if err != nil {
			detached, _ := workflow.NewDisconnectedContext(ctx)
			failure := activities.ImportFailure{
				Command: command,
				Message: "Processing failed; upload a fresh file to try again.",
			}
			err = errors.Join(err, workflow.ExecuteActivity(detached, activities.FailImportActivity, failure).Get(detached, nil))
		}
	}()

	var parsedActivity activities.ParsedActivity
	if err = workflow.ExecuteActivity(
		ctx, activities.ParseActivityFileActivity, input,
	).Get(ctx, &parsedActivity); err != nil {
		return activities.Result{}, err
	}

	save := activities.SaveActivityInput{Command: command, ParsedActivity: parsedActivity}
	if err = workflow.ExecuteActivity(ctx, activities.SaveActivityName, save).Get(ctx, &result); err != nil {
		return activities.Result{}, err
	}

	return result, nil
}
