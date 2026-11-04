package workflowclient_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/workflowclient"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
	"go.temporal.io/sdk/temporal"
)

func TestMutationClientWaitsForBothEntryWorkflows(t *testing.T) {
	t.Parallel()

	engine := newMutationClient(t)
	owner, id := uuid.New(), uuid.New()
	request := models.UpdateActivityRequest{
		ID: id, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportRide))},
	}
	run := mutationRun(t, nil)
	engine.On("ExecuteWorkflow", mock.Anything, mutationOptions(owner, id),
		workflows.UpdateActivityWorkflow, owner, request).
		Return(run, nil).Once()
	engine.On("ExecuteWorkflow", mock.Anything, mutationOptions(owner, id), workflows.DeleteActivityWorkflow, owner, id).
		Return(run, nil).Once()
	require.NoError(t, workflowclient.New(engine).Update(t.Context(), owner, request))
	require.NoError(t, workflowclient.New(engine).Delete(t.Context(), owner, id))
}

func TestMutationClientPreservesStartFailuresAndRejectsConcurrentChanges(t *testing.T) {
	t.Parallel()

	for _, failure := range []struct{ start, expected error }{
		{&serviceerror.WorkflowExecutionAlreadyStarted{}, activity.ErrMutationInProgress},
		{context.DeadlineExceeded, context.DeadlineExceeded},
	} {
		engine := newMutationClient(t)
		engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.DeleteActivityWorkflow,
			mock.Anything, mock.Anything).Return(nil, failure.start).Once()
		require.ErrorIs(t, workflowclient.New(engine).Delete(t.Context(), uuid.New(), uuid.New()), failure.expected)
	}
}

func TestMutationClientPreservesOwnershipAndRequestCancellation(t *testing.T) {
	t.Parallel()

	for _, failure := range []struct{ result, expected error }{
		{temporal.NewNonRetryableApplicationError("missing", workflows.ActivityNotFoundError, nil), activity.ErrNotFound},
		{context.Canceled, context.Canceled},
	} {
		engine := newMutationClient(t)
		engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.DeleteActivityWorkflow,
			mock.Anything, mock.Anything).Return(mutationRun(t, failure.result), nil).Once()
		require.ErrorIs(t, workflowclient.New(engine).Delete(t.Context(), uuid.New(), uuid.New()), failure.expected)
	}
}

func newMutationClient(t *testing.T) *mocks.Client {
	t.Helper()

	engine := &mocks.Client{}

	t.Cleanup(func() { engine.AssertExpectations(t) })

	return engine
}

func mutationRun(t *testing.T, result error) *mocks.WorkflowRun {
	t.Helper()

	run := &mocks.WorkflowRun{}
	run.On("Get", mock.Anything, nil).Return(result)
	t.Cleanup(func() { run.AssertExpectations(t) })

	return run
}

func mutationOptions(owner, id uuid.UUID) client.StartWorkflowOptions {
	return client.StartWorkflowOptions{
		ID: "activity-mutation:" + owner.String() + ":" + id.String(), TaskQueue: workflows.TaskQueue,
		WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE,
		WorkflowIDConflictPolicy:                 enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}
}
