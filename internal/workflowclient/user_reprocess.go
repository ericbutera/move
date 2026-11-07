package workflowclient

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/core/workflowmetadata"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/temporal"
)

func userReprocessID(owner uuid.UUID) string { return "activities-reprocess:" + owner.String() }

func (starter *Activities) ReprocessUserActivities(ctx context.Context, scope activity.UserReprocessScope) error {
	if scope.UserID == uuid.Nil || scope.RequestedBy == uuid.Nil || scope.Before.IsZero() {
		return activity.ErrInvalidReference
	}

	options := startOptions(userReprocessID(scope.UserID))
	workflowmetadata.Apply(&options, starter.indexed, workflowmetadata.Owner{UserID: scope.UserID})

	return starter.execute(ctx, options, workflows.ReprocessUserWorkflow,
		activity.UserReprocessSummary{Scope: scope}, uuid.Nil)
}

// UserReprocessStatus reads the current native execution and its bounded progress/result.
func (starter *Activities) UserReprocessStatus(ctx context.Context, owner uuid.UUID) (activity.UserReprocessStatus, error) {
	result := activity.UserReprocessStatus{WorkflowID: userReprocessID(owner), Status: "not_found"}

	description, err := starter.connection.DescribeWorkflowExecution(ctx, result.WorkflowID, "")
	if _, missing := errors.AsType[*serviceerror.NotFound](err); missing {
		return result, nil
	}

	if err != nil {
		return result, err
	}

	info := description.GetWorkflowExecutionInfo()

	runID := info.GetExecution().GetRunId()
	switch info.GetStatus() {
	case enums.WORKFLOW_EXECUTION_STATUS_RUNNING:
		result.Status = "running"

		return starter.runningUserReprocess(ctx, result, runID)
	case enums.WORKFLOW_EXECUTION_STATUS_CANCELED, enums.WORKFLOW_EXECUTION_STATUS_TERMINATED:
		result.Status = "cancelled"
		result.Message = "Reprocessing stopped. Completed changes remain saved; aggregate publication may still be needed."

		return result, nil
	default:
		return starter.finishedUserReprocess(ctx, result, runID)
	}
}

func (starter *Activities) runningUserReprocess(ctx context.Context, result activity.UserReprocessStatus,
	runID string,
) (activity.UserReprocessStatus, error) {
	counts, err := starter.connection.QueryWorkflow(ctx, result.WorkflowID, runID, workflows.UserReprocessProgressQuery)
	if _, starting := errors.AsType[*serviceerror.QueryFailed](err); starting {
		result.Message = "Progress is not available yet. Refresh or inspect the workflow."

		return result, nil
	}

	if err != nil {
		return result, err
	}

	var progress activity.UserReprocessSummary
	if err := counts.Get(&progress); err != nil {
		return result, err
	}

	result.Summary = &progress

	return result, nil
}

func (starter *Activities) finishedUserReprocess(ctx context.Context, result activity.UserReprocessStatus,
	runID string,
) (activity.UserReprocessStatus, error) {
	var completed activity.UserReprocessSummary

	err := starter.connection.GetWorkflow(ctx, result.WorkflowID, runID).Get(ctx, &completed)

	result.Status = "failed"
	if err == nil {
		result.Status = "completed"
		result.Summary = &completed

		return result, nil
	}

	failure, application := errors.AsType[*temporal.ApplicationError](err)
	if application && failure.Type() == "UserReprocessFailed" {
		result.Message = failure.Message()
		if detailsErr := failure.Details(&completed); detailsErr != nil {
			return result, detailsErr
		}

		if completed.Result.Phase == "finished" {
			result.Status = "partial"
		}

		result.Summary = &completed

		return result, nil
	}

	if _, failed := errors.AsType[*temporal.WorkflowExecutionError](err); failed {
		result.Message = "Reprocessing did not finish. Inspect the workflow before retrying."

		return result, nil
	}

	return result, err
}
