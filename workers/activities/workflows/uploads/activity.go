package uploads

import (
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/workers/activities/workflows"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	UploadActivityWorkflowName = "recording.upload"
	activityImportSuffix       = "/publication"
	FileReferenceVersion       = "source-object-reference"
	ResolveFileActivity        = "recording.retain-completed-upload"
)

// UploadActivity preserves the parent/child sequence of existing executions.
// New submissions start ProcessActivity directly.
func UploadActivity(ctx workflow.Context, command activities.Command) (activities.Result, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute, ScheduleToCloseTimeout: 24 * time.Hour,
		RetryPolicy: &temporal.RetryPolicy{InitialInterval: time.Second, MaximumInterval: 30 * time.Second},
	})

	var activityFile activities.ActivityFile

	if err := workflow.ExecuteActivity(ctx, ResolveFileActivity, command).Get(ctx, &activityFile); err != nil {
		return activities.Result{}, err
	}

	ctx = workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
		WorkflowID: command.WorkflowID() + activityImportSuffix,
	})

	var input any = command
	if workflow.GetVersion(ctx, FileReferenceVersion, workflow.DefaultVersion, 1) != workflow.DefaultVersion {
		input = activities.ImportInput{Command: command, File: &activityFile}
	}

	var result activities.Result
	if err := workflow.ExecuteChildWorkflow(
		ctx, workflows.ProcessActivityWorkflowName, input,
	).Get(ctx, &result); err != nil {
		return activities.Result{}, err
	}

	return result, nil
}
