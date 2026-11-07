package workflowclient_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/workflowclient"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
)

func TestAccountReprocessingReusesAnActiveOwnerRunAndPreservesRequest(t *testing.T) {
	t.Parallel()

	engine := &mocks.Client{}
	scope := activity.UserReprocessScope{UserID: uuid.New(), RequestedBy: uuid.New(), Before: time.Now(), Total: 27}
	engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, workflows.ReprocessUserWorkflow,
		activity.UserReprocessSummary{Scope: scope}, uuid.Nil).Run(func(args mock.Arguments) {
		options, ok := args.Get(1).(client.StartWorkflowOptions)
		require.True(t, ok)
		require.Equal(t, "activities-reprocess:"+scope.UserID.String(), options.ID)
		require.Equal(t, workflows.TaskQueue, options.TaskQueue)
		require.Equal(t, enums.WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING, options.WorkflowIDConflictPolicy)
	}).Return(nil, nil).Once()
	require.NoError(t, workflowclient.New(engine).ReprocessUserActivities(t.Context(), scope))
	require.ErrorIs(t, workflowclient.New(engine).ReprocessUserActivities(t.Context(), activity.UserReprocessScope{}), activity.ErrInvalidReference)
	engine.AssertExpectations(t)
}
