package workflowclient

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/core/workflowmetadata"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
)

func (starter *Segments) WithWorkflowMetadata(indexed bool) *Segments {
	starter.indexed = indexed

	return starter
}

func (starter *Segments) RegenerateSegments(ctx context.Context, state segment.Regeneration) (string, string, error) {
	if err := state.Validate(); err != nil {
		return "", "", err
	}

	options := startOptions("segments-regenerate:" + state.UserID.String())
	options.WorkflowIDConflictPolicy = enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL
	options.WorkflowExecutionErrorWhenAlreadyStarted = true
	workflowmetadata.Apply(&options, starter.indexed, workflowmetadata.Owner{UserID: state.UserID})
	options.Memo["MoveRequestedBy"] = state.RequestedBy.String()

	run, err := starter.connection.ExecuteWorkflow(ctx, options, workflows.SegmentRegenerationWorkflow, state)
	if _, running := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); running {
		return "", "", segment.ErrMutationInProgress
	}

	if err != nil {
		return "", "", err
	}

	return run.GetID(), run.GetRunID(), nil
}
