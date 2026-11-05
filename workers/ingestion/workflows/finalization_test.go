package workflows_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	fitnessflows "github.com/ericbutera/move/workers/fitness/workflows"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func TestImportWaitsForFactsWithoutWaitingForOptionalPresentation(t *testing.T) {
	t.Parallel()

	env := environment()
	env.SetDetachedChildWait(false)
	env.RegisterWorkflowWithOptions(delayedPresentation, workflow.RegisterOptions{
		Name: workflows.EnrichWorkflow, DisableAlreadyRegisteredCheck: true,
	})

	source := activity.Import{UserID: uuid.New()}
	reference := activity.Reference{ID: uuid.New(), UserID: source.UserID, RecordingID: uuid.New()}
	expectOutputs(env, source, reference.RecordingID.String())
	env.OnActivity(workflows.SaveActivity,
		mock.Anything, source, reference.RecordingID.String()).Return(reference, nil).Once()
	expectZoneFacts(env, reference)
	env.OnActivity(fitnessflows.CreateActivityLoad, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.RecordFitnessFailure, mock.Anything, reference, "").Return(nil).Once()
	env.OnActivity(workflows.RecordMatchingFailure, mock.Anything, reference, "").Return(nil).Once()
	env.OnWorkflow(workflows.SegmentMatchesWorkflow, mock.Anything, reference).
		Return(nil).After(time.Minute).Once()
	start := env.Now()
	env.ExecuteWorkflow(workflows.ActivityImport, source)
	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, time.Minute, env.Now().Sub(start))
	env.AssertExpectations(t)
}

func TestLoadFailureKeepsSourceAndDoesNotPreventMatching(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{UserID: uuid.New()}
	reference := activity.Reference{ID: uuid.New(), UserID: source.UserID, RecordingID: uuid.New()}
	expectOutputs(env, source, reference.RecordingID.String())
	env.OnActivity(workflows.SaveActivity,
		mock.Anything, source, reference.RecordingID.String()).Return(reference, nil).Once()
	expectZoneFacts(env, reference)
	env.OnActivity(fitnessflows.CreateActivityLoad, mock.Anything, reference).
		Return(temporal.NewNonRetryableApplicationError("unavailable", "LoadFailed", nil)).Once()
	env.OnActivity(workflows.RecordFitnessFailure, mock.Anything, reference,
		mock.MatchedBy(func(message string) bool { return message != "" })).Return(nil).Once()
	env.OnWorkflow(workflows.SegmentMatchesWorkflow, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.RecordMatchingFailure, mock.Anything, reference, "").Return(nil).Once()
	env.ExecuteWorkflow(workflows.ActivityImport, source)
	require.NoError(t, env.GetWorkflowError())

	var saved string
	require.NoError(t, env.GetWorkflowResult(&saved))
	require.Equal(t, reference.RecordingID.String(), saved)
	env.AssertExpectations(t)
}

func TestExplicitAnalysisRebuildFinalizesAfterFacts(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{UserID: uuid.New()}
	reference := activity.Reference{ID: uuid.New(), UserID: source.UserID}

	env.RegisterWorkflowWithOptions(workflows.FinalizeImport,
		workflow.RegisterOptions{Name: workflows.FinalizeImportWorkflow})
	expectActivityFacts(env, reference)
	env.OnWorkflow(workflows.FinalizeImportWorkflow, mock.Anything, source.UserID).Return(nil).Once()
	env.ExecuteWorkflow(workflows.RebuildAnalysis, source, reference)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func TestFinalizationAttemptsBothAggregateBranchesOnce(t *testing.T) {
	t.Parallel()

	for _, failed := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "fitness-failure"}[failed], func(t *testing.T) {
			t.Parallel()

			var suite testsuite.WorkflowTestSuite

			env := suite.NewTestWorkflowEnvironment()
			env.RegisterWorkflowWithOptions(fitnessflows.FitnessUpdate,
				workflow.RegisterOptions{Name: fitnessflows.UpdateWorkflow})
			env.RegisterWorkflowWithOptions(workflows.RefreshSegments,
				workflow.RegisterOptions{Name: workflows.RefreshSegmentsWorkflow})

			owner := uuid.New()

			var failure error
			if failed {
				failure = temporal.NewNonRetryableApplicationError("unavailable", "FitnessFailed", nil)
			}

			env.OnWorkflow(fitnessflows.UpdateWorkflow, mock.Anything, owner, uuid.Nil).Return(failure).Once()
			env.OnWorkflow(workflows.RefreshSegmentsWorkflow, mock.Anything, owner, uuid.Nil).Return(nil).Once()
			env.ExecuteWorkflow(workflows.FinalizeImport, owner)
			require.Equal(t, failed, env.GetWorkflowError() != nil)
			env.AssertExpectations(t)
		})
	}
}

func delayedPresentation(ctx workflow.Context, _ activity.Import, _ activity.Reference) error {
	return workflow.Sleep(ctx, time.Hour)
}
