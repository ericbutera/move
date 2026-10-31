package uploads

import (
	"time"

	"github.com/ericbutera/move/internal/activities"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

const (
	WorkflowName      = "recording.upload"
	PrepareActivity   = "recording.retain-completed-upload"
	publicationSuffix = "/publication"
)

func Register(runner worker.Worker, recordings *ActivityStore) {
	runner.RegisterWorkflowWithOptions(Workflow, workflow.RegisterOptions{Name: WorkflowName})
	runner.RegisterActivityWithOptions(recordings.Prepare, activity.RegisterOptions{Name: PrepareActivity})
}

// Workflow is reserved before upload creation; native retries wait for complete bytes.
func Workflow(ctx workflow.Context, command activities.Command) (activities.Result, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute, ScheduleToCloseTimeout: 24 * time.Hour,
		RetryPolicy: &temporal.RetryPolicy{InitialInterval: time.Second, MaximumInterval: 30 * time.Second},
	})
	if err := workflow.ExecuteActivity(ctx, PrepareActivity, command).Get(ctx, nil); err != nil {
		return activities.Result{}, err
	}

	ctx = workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
		WorkflowID: command.WorkflowID() + publicationSuffix,
	})

	var result activities.Result
	if err := workflow.ExecuteChildWorkflow(ctx, activities.WorkflowName, command).Get(ctx, &result); err != nil {
		return activities.Result{}, err
	}

	if !result.Matches(command) {
		return activities.Result{}, activities.ErrMismatchedImport
	}

	return result, nil
}
