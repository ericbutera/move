package workflowclient

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
)

// Update waits for the edit and durable analysis handoff, not the analysis itself.
func (starter *Activities) Update(ctx context.Context, owner uuid.UUID, request models.UpdateActivityRequest) error {
	return starter.mutate(ctx, owner, request.ID, workflows.UpdateActivityWorkflow, owner, request)
}

func (starter *Activities) Delete(ctx context.Context, owner, id uuid.UUID) error {
	return starter.mutate(ctx, owner, id, workflows.DeleteActivityWorkflow, owner, id)
}

func (starter *Activities) mutate(ctx context.Context, owner, id uuid.UUID, name string, args ...any) error {
	run, err := starter.connection.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID: "activity-mutation:" + owner.String() + ":" + id.String(), TaskQueue: workflows.TaskQueue,
		WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
		WorkflowIDConflictPolicy:                 enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}, name, args...)
	if _, running := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); running {
		return activity.ErrMutationInProgress
	}

	if err != nil {
		return err
	}

	// Request cancellation stops waiting; the accepted workflow continues independently.
	err = run.Get(ctx, nil)
	if failure, ok := errors.AsType[*temporal.ApplicationError](err); ok &&
		failure.Type() == workflows.ActivityNotFoundError {
		return activity.ErrNotFound
	}

	return err
}
