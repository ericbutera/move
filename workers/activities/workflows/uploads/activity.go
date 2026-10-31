package uploads

import (
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/ericbutera/move/workers/activities/workflows"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	UploadActivityWorkflowName = "recording.upload"
	activityImportSuffix       = "/publication"
)

// UploadActivity retains the complete upload and awaits the shared activity import.
func UploadActivity(ctx workflow.Context, command activities.Command) (activities.Result, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute, ScheduleToCloseTimeout: 24 * time.Hour,
		RetryPolicy: &temporal.RetryPolicy{InitialInterval: time.Second, MaximumInterval: 30 * time.Second},
	})
	if err := workflow.ExecuteActivity(ctx, uploads.RetainUploadActivity, command).Get(ctx, nil); err != nil {
		return activities.Result{}, err
	}

	ctx = workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
		WorkflowID: command.WorkflowID() + activityImportSuffix,
	})

	var result activities.Result
	if err := workflow.ExecuteChildWorkflow(
		ctx, workflows.ProcessActivityWorkflowName, command,
	).Get(ctx, &result); err != nil {
		return activities.Result{}, err
	}

	if !result.Matches(command) {
		return activities.Result{}, workflows.ErrMismatchedImport
	}

	return result, nil
}
