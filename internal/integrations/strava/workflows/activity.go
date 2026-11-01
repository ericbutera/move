// Package workflows defines Strava activity import orchestration.
package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activities"
	"github.com/google/uuid"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	Name                = "strava.activity.import"
	TaskQueue           = "move-strava"
	PrepareActivityFile = "strava.activity.prepare-file"
)

// ImportInput identifies an activity delivery; ActivityFile bytes stay outside workflow history.
type ImportInput struct {
	UserID     uuid.UUID `json:"user_id"`
	DeliveryID uuid.UUID `json:"delivery_id"`
}

func (input ImportInput) WorkflowID() string {
	return Name + "/" + input.UserID.String() + "/" + input.DeliveryID.String()
}

// ImportActivity prepares one ActivityFile, then awaits the shared activity importer.
func ImportActivity(ctx workflow.Context, input ImportInput) (activities.Result, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Minute, ScheduleToCloseTimeout: 24 * time.Hour,
		RetryPolicy: &temporal.RetryPolicy{MaximumAttempts: 3},
	})

	var activity activities.ImportInput
	if err := workflow.ExecuteActivity(ctx, PrepareActivityFile, input).Get(ctx, &activity); err != nil {
		return activities.Result{}, err
	}

	ctx = workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
		WorkflowID: activity.WorkflowID(), TaskQueue: activities.TaskQueue,
		WorkflowIDReusePolicy: enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
		ParentClosePolicy:     enums.PARENT_CLOSE_POLICY_REQUEST_CANCEL, WaitForCancellation: true,
	})

	var result activities.Result

	err := workflow.ExecuteChildWorkflow(ctx, activities.WorkflowName, activity).Get(ctx, &result)

	return result, err
}
