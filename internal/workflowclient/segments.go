package workflowclient

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
)

type Segments struct{ connection client.Client }

func NewSegments(connection client.Client) *Segments { return &Segments{connection: connection} }

func (starter *Segments) RebuildSegments(ctx context.Context, reference segment.Reference) error {
	options := client.StartWorkflowOptions{
		ID: "segments:" + reference.UserID.String() + ":" + reference.ID.String() + ":" +
			reference.CreatedAt.UTC().Format(time.RFC3339Nano), TaskQueue: workflows.TaskQueue,
		WorkflowIDReusePolicy:    enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
		WorkflowIDConflictPolicy: enums.WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING,
	}
	if reference.Replacement != nil {
		options.WorkflowIDConflictPolicy = enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL
		options.WorkflowExecutionErrorWhenAlreadyStarted = true
	}

	_, err := starter.connection.ExecuteWorkflow(ctx, options, workflows.SegmentRebuildWorkflow, reference)
	if _, running := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); running {
		return segment.ErrMutationInProgress
	}

	return err
}

// DeleteSegment waits for deletion and the durable refresh handoff, not the refresh itself.
func (starter *Segments) DeleteSegment(ctx context.Context, reference segment.Reference) error {
	run, err := starter.connection.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID: "segment-mutation:" + reference.UserID.String() + ":" + reference.ID.String(), TaskQueue: workflows.TaskQueue,
		WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
		WorkflowIDConflictPolicy:                 enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}, workflows.DeleteSegmentWorkflow, reference)
	if _, running := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); running {
		return segment.ErrMutationInProgress
	}

	if err != nil {
		return err
	}

	// Cancelling the HTTP wait does not cancel the accepted workflow.
	err = run.Get(ctx, nil)
	if failure, ok := errors.AsType[*temporal.ApplicationError](err); ok &&
		failure.Type() == workflows.SegmentNotFoundError {
		return segment.ErrNotFound
	}

	return err
}
