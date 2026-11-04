package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

func TestPresentationFailuresDoNotPreventIndependentOutputs(t *testing.T) {
	t.Parallel()

	for _, failed := range []string{
		workflows.CreateActivityViews, workflows.CreateClimbs, workflows.CreateHeartRateZones,
	} {
		t.Run(failed, func(t *testing.T) {
			t.Parallel()

			env, source, reference := presentationEnvironment()
			expectPresentation(env, source, reference, failed)
			env.ExecuteWorkflow(workflows.EnrichActivity, source, reference)
			require.Error(t, env.GetWorkflowError())
			env.AssertExpectations(t)
		})
	}
}

func presentationEnvironment() (*testsuite.TestWorkflowEnvironment, activity.Import, activity.Reference) {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()

	steps := &ingestion.Activities{}
	for name, implementation := range map[string]any{
		workflows.CreatePreviewImage:         steps.CreatePreviewImage,
		workflows.CreateHeatmapContribution:  steps.CreateHeatmapContribution,
		workflows.CreateActivityViews:        steps.CreateActivityViews,
		workflows.CreateClimbs:               steps.CreateClimbs,
		workflows.CreateHeartRateZones:       steps.CreateHeartRateZones,
		workflows.RecordHeartRateZoneFailure: steps.RecordHeartRateZoneFailure,
		workflows.RecordViewFailure:          steps.RecordViewFailure,
		workflows.RecordClimbFailure:         steps.RecordClimbFailure,
		workflows.ResolveLocation:            steps.ResolveLocation,
	} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	source := activity.Import{UserID: uuid.New()}
	reference := activity.Reference{UserID: source.UserID, ID: uuid.New(), RecordingID: uuid.New()}

	return env, source, reference
}

func expectPresentation(env *testsuite.TestWorkflowEnvironment, source activity.Import,
	reference activity.Reference, failed string,
) {
	env.OnActivity(workflows.CreatePreviewImage, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.CreateHeatmapContribution, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.ResolveLocation, mock.Anything, source, reference).Return(nil).Once()

	for stage, status := range map[string]string{
		workflows.CreateActivityViews:  workflows.RecordViewFailure,
		workflows.CreateClimbs:         workflows.RecordClimbFailure,
		workflows.CreateHeartRateZones: workflows.RecordHeartRateZoneFailure,
	} {
		var failure error
		if stage == failed {
			failure = temporal.NewNonRetryableApplicationError("unavailable output", "InvalidRecording", nil)
		}

		if stage == workflows.CreateActivityViews {
			env.OnActivity(stage, mock.Anything, source, reference.RecordingID.String()).Return(failure).Once()
		} else {
			env.OnActivity(stage, mock.Anything, reference).Return(failure).Once()
		}

		env.OnActivity(status, mock.Anything, reference,
			mock.MatchedBy(func(message string) bool { return (message != "") == (failure != nil) })).Return(nil).Once()
	}
}

func TestPresentationStartFailureIsSavedWithoutBlockingActivityFacts(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{RawActivity: "file:///ride.fit"}
	reference := activity.Reference{RecordingID: uuid.New()}
	expectOutputs(env, source, reference.RecordingID.String())
	env.OnActivity(workflows.SaveActivity, mock.Anything, source, reference.RecordingID.String()).
		Return(reference, nil).Once()
	env.OnWorkflow(workflows.EnrichWorkflow, mock.Anything, source, reference).
		Return(testsuite.ErrMockStartChildWorkflowFailed).Once()
	env.OnActivity(workflows.RecordViewFailure, mock.Anything, reference,
		mock.MatchedBy(func(message string) bool { return message != "" })).Return(nil).Once()
	env.OnActivity(workflows.RecordClimbFailure, mock.Anything, reference,
		mock.MatchedBy(func(message string) bool { return message != "" })).Return(nil).Once()
	env.OnActivity(workflows.RecordHeartRateZoneFailure, mock.Anything, reference,
		mock.MatchedBy(func(message string) bool { return message != "" })).Return(nil).Once()
	expectActivityFacts(env, reference)
	env.ExecuteWorkflow(workflows.ActivityImport, source)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}
