package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	fitnessflows "github.com/ericbutera/move/workers/fitness/workflows"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

func expectZoneFacts(env *testsuite.TestWorkflowEnvironment, reference activity.Reference) {
	env.OnActivity(workflows.CreateHeartRateZones, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.RecordHeartRateZoneFailure, mock.Anything, reference, "").Return(nil).Once()
}

func TestZoneFailureDoesNotPublishFallbackLoadOrBlockMatching(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{}
	reference := activity.Reference{}
	expectOutputs(env, source, reference.RecordingID.String())
	env.OnActivity(workflows.SaveActivity, mock.Anything, source, reference.RecordingID.String()).Return(reference, nil).Once()

	failure := temporal.NewNonRetryableApplicationError("zones unavailable", "ZonesFailed", nil)
	env.OnActivity(workflows.CreateHeartRateZones, mock.Anything, reference).Return(failure).Once()

	for _, name := range []string{workflows.RecordHeartRateZoneFailure, workflows.RecordFitnessFailure} {
		env.OnActivity(name, mock.Anything, reference, mock.MatchedBy(func(message string) bool { return message != "" })).Return(nil).Once()
	}

	env.OnWorkflow(workflows.SegmentMatchesWorkflow, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.RecordMatchingFailure, mock.Anything, reference, "").Return(nil).Once()
	env.ExecuteWorkflow(workflows.ActivityImport, source)
	require.NoError(t, env.GetWorkflowError())
	env.AssertActivityNotCalled(t, fitnessflows.CreateActivityLoad, mock.Anything, reference)
	env.AssertExpectations(t)
}
