package workflows

import (
	"errors"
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

// DeleteSegment owns deletion before invalidation and durably starts independent metadata refreshes.
func DeleteSegment(ctx workflow.Context, reference segment.Reference) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: time.Minute})
	if err := workflow.ExecuteActivity(ctx, ApplySegmentDeletion, reference).Get(ctx, nil); err != nil {
		return err
	}

	child := workflow.WithChildOptions(ctx,
		workflow.ChildWorkflowOptions{ParentClosePolicy: enums.PARENT_CLOSE_POLICY_ABANDON})

	var result error

	for _, name := range []string{RefreshMatchingSummariesWorkflow, RefreshActivityAchievementsWorkflow} {
		started := workflow.ExecuteChildWorkflow(child, name, reference.UserID, uuid.Nil).GetChildWorkflowExecution()
		result = errors.Join(result, started.Get(ctx, nil))
	}

	return result
}
