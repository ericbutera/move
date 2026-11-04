package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/workers/fitness/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func TestDailyParentUpdatesEachOwnerOnceAndContinuesAfterAnOwnerFails(t *testing.T) {
	t.Parallel()

	env := fitnessEnvironment()
	env.RegisterWorkflowWithOptions(workflows.FitnessUpdate, workflow.RegisterOptions{Name: workflows.UpdateWorkflow})

	owners := []uuid.UUID{uuid.New(), uuid.New()}
	env.OnActivity(workflows.ListFitnessOwners, mock.Anything, uuid.Nil).Return(owners, nil).Once()
	env.OnWorkflow(workflows.UpdateWorkflow, mock.Anything, owners[0], uuid.Nil).
		Return(temporal.NewNonRetryableApplicationError("failed", "FitnessFailed", nil)).Once()
	env.OnWorkflow(workflows.UpdateWorkflow, mock.Anything, owners[1], uuid.Nil).Return(nil).Once()
	env.ExecuteWorkflow(workflows.DailyFitness, uuid.Nil, 0)

	var failure *temporal.ApplicationError
	require.ErrorAs(t, env.GetWorkflowError(), &failure)
	require.Equal(t, "FitnessDailyFailed", failure.Type())
	require.Contains(t, failure.Error(), "1 fitness owners failed")
	env.AssertExpectations(t)
}

func TestDailyParentContinuesAtTheLastOwnerAfterOneBoundedPage(t *testing.T) {
	t.Parallel()

	env := fitnessEnvironment()
	env.RegisterWorkflowWithOptions(workflows.FitnessUpdate, workflow.RegisterOptions{Name: workflows.UpdateWorkflow})

	owners := make([]uuid.UUID, workflows.PageSize)
	for index := range owners {
		owners[index] = uuid.New()
		env.OnWorkflow(workflows.UpdateWorkflow, mock.Anything, owners[index], uuid.Nil).Return(nil).Once()
	}

	env.OnActivity(workflows.ListFitnessOwners, mock.Anything, uuid.Nil).Return(owners, nil).Once()
	env.ExecuteWorkflow(workflows.DailyFitness, uuid.Nil, 0)

	var continuation *workflow.ContinueAsNewError
	require.ErrorAs(t, env.GetWorkflowError(), &continuation)
	require.Equal(t, "DailyFitness", continuation.WorkflowType.Name)
	env.AssertExpectations(t)
}

func TestDailyParentCompletesWhenThereAreNoTrackedOwners(t *testing.T) {
	t.Parallel()

	env := fitnessEnvironment()
	env.OnActivity(workflows.ListFitnessOwners, mock.Anything, uuid.Nil).Return([]uuid.UUID{}, nil).Once()
	env.ExecuteWorkflow(workflows.DailyFitness, uuid.Nil, 0)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}
