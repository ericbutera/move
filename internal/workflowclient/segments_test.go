package workflowclient_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/workflowclient"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
)

func TestSegmentDeletionClientWaitsForDurableHandoff(t *testing.T) {
	t.Parallel()

	engine := newMutationClient(t)
	reference := segmentMutationReference()
	options := client.StartWorkflowOptions{
		ID: "segment-mutation:" + reference.UserID.String() + ":" + reference.ID.String(), TaskQueue: workflows.TaskQueue,
		WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
		WorkflowIDConflictPolicy:                 enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}
	engine.On("ExecuteWorkflow", mock.Anything, options, workflows.DeleteSegmentWorkflow, reference).
		Return(mutationRun(t, nil), nil).Once()
	require.NoError(t, workflowclient.NewSegments(engine).DeleteSegment(t.Context(), reference))
}

func TestSegmentDeletionClientPreservesFailuresAndCancellation(t *testing.T) {
	t.Parallel()

	for _, failure := range []struct{ start, result, expected error }{
		{start: &serviceerror.WorkflowExecutionAlreadyStarted{}, expected: segment.ErrMutationInProgress},
		{start: context.DeadlineExceeded, expected: context.DeadlineExceeded},
		{result: context.Canceled, expected: context.Canceled},
		{
			result:   temporal.NewNonRetryableApplicationError("missing", workflows.SegmentNotFoundError, nil),
			expected: segment.ErrNotFound,
		},
	} {
		engine := newMutationClient(t)

		var run client.WorkflowRun
		if failure.start == nil {
			run = mutationRun(t, failure.result)
		}

		engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.DeleteSegmentWorkflow, mock.Anything).
			Return(run, failure.start).Once()
		require.ErrorIs(t, workflowclient.NewSegments(engine).DeleteSegment(t.Context(), segmentMutationReference()),
			failure.expected)
	}
}

func TestSegmentRebuildClientPreservesDefinitionHandoff(t *testing.T) {
	t.Parallel()

	engine := newMutationClient(t)
	owner, id := uuid.New(), uuid.New()
	engine.On("ExecuteWorkflow", mock.Anything, mock.Anything,
		workflows.SegmentRebuildWorkflow, owner, id, uuid.Nil).Return(nil, nil).Once()
	require.NoError(t, workflowclient.NewSegments(engine).RebuildSegments(t.Context(), owner, id))
}

func segmentMutationReference() segment.Reference {
	return segment.Reference{ID: uuid.New(), UserID: uuid.New(), CreatedAt: time.Date(2026, 11, 4, 1, 0, 0, 0, time.UTC)}
}
