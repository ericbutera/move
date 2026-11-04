package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/workflow"
)

const (
	DeleteSegmentWorkflow = "segment.delete"
	ApplySegmentDeletion  = "segment.apply-deletion"
	SegmentNotFoundError  = "SegmentNotFound"
)

// DeleteSegment owns deletion before invalidation and durably starts one refresh.
func DeleteSegment(ctx workflow.Context, reference segment.Reference) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: time.Minute})
	if err := workflow.ExecuteActivity(ctx, ApplySegmentDeletion, reference).Get(ctx, nil); err != nil {
		return err
	}

	child := workflow.WithChildOptions(ctx,
		workflow.ChildWorkflowOptions{ParentClosePolicy: enums.PARENT_CLOSE_POLICY_ABANDON})

	return workflow.ExecuteChildWorkflow(child, RefreshActivityAchievementsWorkflow, reference.UserID, uuid.Nil).
		GetChildWorkflowExecution().Get(ctx, nil)
}
