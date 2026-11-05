package workflows_test

import (
	"io"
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

func enrichedActivity(workflow.Context, activity.Import, activity.Reference) error { return nil }

func environment() *testsuite.TestWorkflowEnvironment {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()

	steps := &ingestion.Activities{}
	env.RegisterActivityWithOptions(steps.CreateHeartRateZones, sdkactivity.RegisterOptions{Name: workflows.CreateHeartRateZones})

	for name, implementation := range map[string]any{
		workflows.CreateActivitySamples:    steps.CreateActivitySamples,
		workflows.CreateActivityDetail:     steps.CreateActivityDetail,
		workflows.CreateActivitySummary:    steps.CreateActivitySummary,
		workflows.CreateActivityRoute:      steps.CreateActivityRoute,
		workflows.SaveActivity:             steps.SaveActivity,
		workflows.PrepareMetadata:          steps.PrepareMetadata,
		workflows.CreateReplacementSamples: steps.CreateReplacementSamples,
		workflows.SaveReplacementActivity:  steps.SaveReplacementActivity,
	} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	env.RegisterWorkflowWithOptions(enrichedActivity, workflow.RegisterOptions{Name: workflows.EnrichWorkflow})

	env.RegisterWorkflowWithOptions(enrichedActivity, workflow.RegisterOptions{Name: workflows.RebuildAnalysisWorkflow})

	fitness := &fitnessworker.Activities{}
	env.RegisterActivityWithOptions(fitness.CreateActivityLoad,
		sdkactivity.RegisterOptions{Name: fitnessflows.CreateActivityLoad})
	env.RegisterActivityWithOptions(steps.RecordFitnessFailure,
		sdkactivity.RegisterOptions{Name: workflows.RecordFitnessFailure})
	env.RegisterActivityWithOptions(steps.RecordHeartRateZoneFailure,
		sdkactivity.RegisterOptions{Name: workflows.RecordHeartRateZoneFailure})
	env.RegisterActivityWithOptions(steps.RecordClimbFailure,
		sdkactivity.RegisterOptions{Name: workflows.RecordClimbFailure})
	env.RegisterActivityWithOptions(steps.RecordViewFailure,
		sdkactivity.RegisterOptions{Name: workflows.RecordViewFailure})

	env.RegisterActivityWithOptions(steps.RecordMatchingFailure,
		sdkactivity.RegisterOptions{Name: workflows.RecordMatchingFailure})
	env.RegisterWorkflowWithOptions(workflows.SegmentMatches,
		workflow.RegisterOptions{Name: workflows.SegmentMatchesWorkflow})

	return env
}

func expectOutputs(env *testsuite.TestWorkflowEnvironment, source activity.Import, id string) {
	env.OnActivity(workflows.CreateActivitySamples, mock.Anything, source).Return(id, nil).Once()

	for _, name := range []string{
		workflows.CreateActivityDetail,
		workflows.CreateActivitySummary, workflows.CreateActivityRoute,
	} {
		env.OnActivity(name, mock.Anything, source, id).Return(nil).Once()
	}
}

func TestSourcePublicationCompletesBeforeOptionalAnalysis(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{RawActivity: "file:///ride.fit"}
	reference := activity.Reference{RecordingID: uuid.New()}
	expectOutputs(env, source, reference.RecordingID.String())
	env.OnActivity(workflows.SaveActivity,
		mock.Anything, source, reference.RecordingID.String()).Return(reference, nil).Once()
	expectActivityFacts(env, reference)
	env.ExecuteWorkflow(workflows.ActivityImport, source)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func TestSampleFailurePreventsDependentStagesAndSelection(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{RawActivity: "file:///ride.gpx"}
	env.OnActivity(workflows.CreateActivitySamples, mock.Anything, source).
		Return("", temporal.NewNonRetryableApplicationError("invalid file", "InvalidRecording", nil)).Once()
	env.ExecuteWorkflow(workflows.ActivityImport, source)
	require.Error(t, env.GetWorkflowError())
	env.AssertNotCalled(t, workflows.SaveActivity, mock.Anything, mock.Anything, mock.Anything)
	env.AssertNotCalled(t, workflows.EnrichWorkflow, mock.Anything, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}

func TestSummaryRetriesWithoutRepeatingNativeDecoding(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{RawActivity: "file:///ride.gpx"}
	reference := activity.Reference{RecordingID: uuid.New()}
	id := reference.RecordingID.String()
	env.OnActivity(workflows.CreateActivitySamples, mock.Anything, source).Return(id, nil).Once()
	env.OnActivity(workflows.CreateActivityDetail, mock.Anything, source, id).Return(nil).Once()
	env.OnActivity(workflows.CreateActivitySummary, mock.Anything, source, id).Return(io.ErrUnexpectedEOF).Once()
	env.OnActivity(workflows.CreateActivitySummary, mock.Anything, source, id).Return(nil).Once()
	env.OnActivity(workflows.CreateActivityRoute, mock.Anything, source, id).Return(nil).Once()
	env.OnActivity(workflows.SaveActivity, mock.Anything, source, id).Return(reference, nil).Once()
	expectActivityFacts(env, reference)
	env.ExecuteWorkflow(workflows.ActivityImport, source)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func expectActivityFacts(env *testsuite.TestWorkflowEnvironment, reference activity.Reference) {
	expectZoneFacts(env, reference)
	env.OnActivity(fitnessflows.CreateActivityLoad, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.RecordFitnessFailure, mock.Anything, reference, "").Return(nil).Once()
	env.OnWorkflow(workflows.SegmentMatchesWorkflow, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.RecordMatchingFailure, mock.Anything, reference, "").Return(nil).Once()
}
