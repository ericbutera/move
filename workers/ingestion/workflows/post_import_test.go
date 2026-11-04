package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	fitnessworker "github.com/ericbutera/move/workers/fitness"
	fitnessflows "github.com/ericbutera/move/workers/fitness/workflows"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func postImportEnvironment() *testsuite.TestWorkflowEnvironment {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	fitness := &fitnessworker.Activities{}
	steps := &ingestion.Activities{}

	env.RegisterActivityWithOptions(fitness.CreateActivityLoad,
		sdkactivity.RegisterOptions{Name: fitnessflows.CreateActivityLoad})
	env.RegisterActivityWithOptions(steps.RecordFitnessFailure,
		sdkactivity.RegisterOptions{Name: workflows.RecordFitnessFailure})
	env.RegisterWorkflowWithOptions(fitnessflows.FitnessUpdate,
		workflow.RegisterOptions{Name: fitnessflows.UpdateWorkflow})
	env.RegisterWorkflowWithOptions(workflows.EnrichActivity,
		workflow.RegisterOptions{Name: workflows.EnrichWorkflow})

	return env
}

func TestNewRideUpdatesFitnessExactlyOnceBeforeSegmentAnalysis(t *testing.T) {
	t.Parallel()

	for _, failed := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "fitness-failure"}[failed], func(t *testing.T) {
			t.Parallel()

			env := postImportEnvironment()
			source := activity.Import{UserID: uuid.New()}
			reference := activity.Reference{ID: uuid.New(), UserID: source.UserID}
			order := []string{}

			env.OnActivity(fitnessflows.CreateActivityLoad, mock.Anything, reference).Return(nil).
				Run(func(mock.Arguments) { order = append(order, "load") }).Once()

			var updateErr error
			if failed {
				updateErr = temporal.NewNonRetryableApplicationError("unavailable", "FitnessFailed", nil)
			}

			env.OnWorkflow(fitnessflows.UpdateWorkflow, mock.Anything, source.UserID, uuid.Nil).Return(updateErr).
				Run(func(mock.Arguments) { order = append(order, "fitness") }).Once()
			env.OnActivity(workflows.RecordFitnessFailure, mock.Anything, reference,
				mock.MatchedBy(func(message string) bool { return (message != "") == failed })).Return(nil).Once()
			env.OnWorkflow(workflows.EnrichWorkflow, mock.Anything, source, reference).Return(nil).
				Run(func(mock.Arguments) { order = append(order, "segments") }).Once()
			env.ExecuteWorkflow(workflows.PostImport, source, reference)

			if failed {
				require.Error(t, env.GetWorkflowError())
			} else {
				require.NoError(t, env.GetWorkflowError())
			}

			require.Equal(t, []string{"load", "fitness", "segments"}, order)
			env.AssertExpectations(t)
		})
	}
}

func TestAnalysisRebuildDoesNotPublishFitnessHistory(t *testing.T) {
	t.Parallel()

	env := postImportEnvironment()
	source := activity.Import{UserID: uuid.New()}
	reference := activity.Reference{ID: uuid.New(), UserID: source.UserID}
	env.OnActivity(fitnessflows.CreateActivityLoad, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.RecordFitnessFailure, mock.Anything, reference, "").Return(nil).Once()
	env.OnWorkflow(workflows.EnrichWorkflow, mock.Anything, source, reference).Return(nil).Once()
	env.ExecuteWorkflow(workflows.RebuildAnalysis, source, reference)
	require.NoError(t, env.GetWorkflowError())
	env.AssertNotCalled(t, fitnessflows.UpdateWorkflow, mock.Anything, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}
