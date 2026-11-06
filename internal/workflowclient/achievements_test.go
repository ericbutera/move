package workflowclient_test

import (
	"testing"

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

func TestAchievementRepairStartsOnlyTheRequestedOwnerAndReusesAnActiveRun(t *testing.T) {
	t.Parallel()

	engine := &mocks.Client{}
	owner := uuid.New()
	engine.On("ExecuteWorkflow", mock.Anything, mock.MatchedBy(func(options client.StartWorkflowOptions) bool {
		return options.ID == "achievements-rebuild:"+owner.String() && options.TaskQueue == workflows.TaskQueue && options.WorkflowIDConflictPolicy == enums.WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING
	}), workflows.RebuildUserAchievementsWorkflow, owner, uuid.Nil).Return(nil, nil).Once()
	require.NoError(t, workflowclient.New(engine).RebuildAchievements(t.Context(), owner))
	engine.AssertExpectations(t)
}

func TestAchievementRepairClientRejectsAnEmptyOwner(t *testing.T) {
	t.Parallel()

	engine := &mocks.Client{}
	require.ErrorIs(t, workflowclient.New(engine).RebuildAchievements(t.Context(), uuid.Nil), activity.ErrInvalidReference)
	engine.AssertNotCalled(t, "ExecuteWorkflow", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}
