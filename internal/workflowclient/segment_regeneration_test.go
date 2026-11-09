package workflowclient_test

import (
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/workflowclient"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
)

func regenerationState() segment.Regeneration {
	reference := segmentMutationReference()
	reference.SHA256, reference.Rematch = "saved-source", true

	return segment.Regeneration{UserID: reference.UserID, RequestedBy: uuid.New(), Segments: []segment.Reference{reference}}
}

func TestRegenerationClientStartsOneAuditedTaskAndReturnsItsRun(t *testing.T) {
	t.Parallel()

	engine := newMutationClient(t)
	state := regenerationState()
	run := &mocks.WorkflowRun{}
	run.On("GetID").Return("batch").Once()
	run.On("GetRunID").Return("run").Once()
	t.Cleanup(func() { run.AssertExpectations(t) })
	engine.On("ExecuteWorkflow", mock.Anything, mock.MatchedBy(func(options client.StartWorkflowOptions) bool {
		return options.ID == "segments-regenerate:"+state.UserID.String() &&
			options.WorkflowIDConflictPolicy == enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL &&
			options.WorkflowIDReusePolicy == enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE &&
			options.WorkflowExecutionErrorWhenAlreadyStarted && options.Memo["MoveRequestedBy"] == state.RequestedBy.String() &&
			options.Memo["MoveUserId"] == state.UserID.String() && options.TaskQueue == workflows.TaskQueue
	}), workflows.SegmentRegenerationWorkflow, state).Return(run, nil).Once()
	workflowID, runID, err := workflowclient.NewSegments(engine).WithWorkflowMetadata(true).RegenerateSegments(t.Context(), state)
	require.NoError(t, err)
	require.Equal(t, "batch", workflowID)
	require.Equal(t, "run", runID)
}

func TestRegenerationClientRejectsConcurrentTasksAndInvalidScopes(t *testing.T) {
	t.Parallel()

	engine := newMutationClient(t)
	starter := workflowclient.NewSegments(engine)
	_, _, err := starter.RegenerateSegments(t.Context(), segment.Regeneration{})
	require.ErrorIs(t, err, segment.ErrInvalidReference)
	engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.SegmentRegenerationWorkflow, mock.Anything).
		Return(nil, &serviceerror.WorkflowExecutionAlreadyStarted{}).Once()

	_, _, err = starter.RegenerateSegments(t.Context(), regenerationState())
	require.ErrorIs(t, err, segment.ErrMutationInProgress)
}
