package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/fitness"
	"github.com/ericbutera/move/workers/fitness/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func TestFitnessBackfillCalculatesSelectedLoadsBeforeDailyPublication(t *testing.T) {
	t.Parallel()

	env := fitnessEnvironment()

	owner := uuid.New()
	reference := activity.Reference{ID: uuid.New(), UserID: owner, RecordingID: uuid.New()}
	order := []string{}

	env.OnActivity(workflows.ListFitnessActivities,
		mock.Anything, owner, uuid.Nil).Return([]activity.Reference{reference}, nil).Once()
	env.OnActivity(workflows.CreateActivityLoad, mock.Anything, reference).Return(nil).
		Run(func(mock.Arguments) { order = append(order, "load") }).Once()
	env.OnActivity(workflows.PublishFitnessDays, mock.Anything, owner).Return(nil).
		Run(func(mock.Arguments) { order = append(order, "days") }).Once()
	env.OnActivity(workflows.RecordFitnessRebuildFailure, mock.Anything, owner, "").Return(nil).Once()
	env.ExecuteWorkflow(workflows.FitnessRebuild, owner, uuid.Nil)
	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, []string{"load", "days"}, order)
	env.AssertExpectations(t)
}

func fitnessEnvironment() *testsuite.TestWorkflowEnvironment {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()

	steps := &fitness.Activities{}
	for name, implementation := range map[string]any{
		workflows.ListFitnessOwners:           steps.ListFitnessOwners,
		workflows.ListPendingActivityLoads:    steps.ListPendingActivityLoads,
		workflows.ListFitnessActivities:       steps.ListFitnessActivities,
		workflows.CreateActivityLoad:          steps.CreateActivityLoad,
		workflows.PublishFitnessDays:          steps.PublishFitnessDays,
		workflows.RecordFitnessRebuildFailure: steps.RecordFitnessRebuildFailure,
	} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	return env
}

func TestOrdinaryUpdateRepairsMissingFactsAndPublishesHistoryOnce(t *testing.T) {
	t.Parallel()

	env := fitnessEnvironment()
	owner := uuid.New()
	reference := activity.Reference{UserID: owner, ID: uuid.New(), RecordingID: uuid.New()}
	env.OnActivity(workflows.ListPendingActivityLoads, mock.Anything, owner, uuid.Nil).
		Return([]activity.Reference{reference}, nil).Once()
	env.OnActivity(workflows.CreateActivityLoad, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.PublishFitnessDays, mock.Anything, owner).Return(nil).Once()
	env.OnActivity(workflows.RecordFitnessRebuildFailure, mock.Anything, owner, "").Return(nil).Once()
	env.ExecuteWorkflow(workflows.FitnessUpdate, owner, uuid.Nil)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func TestUpdateContinuesWithoutPublishingBetweenLoadPages(t *testing.T) {
	t.Parallel()

	env := fitnessEnvironment()
	owner := uuid.New()

	references := make([]activity.Reference, workflows.PageSize)
	for index := range references {
		references[index] = activity.Reference{UserID: owner, ID: uuid.New()}
		env.OnActivity(workflows.CreateActivityLoad, mock.Anything, references[index]).Return(nil).Once()
	}

	env.OnActivity(workflows.ListPendingActivityLoads, mock.Anything, owner, uuid.Nil).Return(references, nil).Once()
	env.ExecuteWorkflow(workflows.FitnessUpdate, owner, uuid.Nil)

	var continuation *workflow.ContinueAsNewError
	require.ErrorAs(t, env.GetWorkflowError(), &continuation)
	env.AssertNotCalled(t, workflows.PublishFitnessDays, mock.Anything, owner)
	env.AssertExpectations(t)
}
