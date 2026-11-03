package workflows_test

import (
	"io"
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

func environment() *testsuite.TestWorkflowEnvironment {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	steps := &ingestion.Activities{}

	for name, implementation := range map[string]any{
		workflows.CreateActivitySamples: steps.CreateActivitySamples,
		workflows.CreateActivityDetail:  steps.CreateActivityDetail,
		workflows.CreateActivitySummary: steps.CreateActivitySummary,
		workflows.CreateActivityRoute:   steps.CreateActivityRoute,
		workflows.CreateActivityViews:   steps.CreateActivityViews,
		workflows.MatchActivitySegments: steps.MatchActivitySegments,
		workflows.SaveActivity:          steps.SaveActivity,
		workflows.ResolveLocation:       steps.ResolveLocation,
	} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	return env
}

func expectOutputs(env *testsuite.TestWorkflowEnvironment, source activity.Import, id string) {
	env.OnActivity(workflows.MatchActivitySegments, mock.Anything, mock.Anything).Return(nil).Once()
	env.OnActivity(workflows.CreateActivitySamples, mock.Anything, source).Return(id, nil).Once()

	for _, name := range []string{
		workflows.CreateActivityDetail, workflows.CreateActivitySummary,
		workflows.CreateActivityRoute, workflows.CreateActivityViews,
	} {
		env.OnActivity(name, mock.Anything, source, id).Return(nil).Once()
	}
}

func TestImportSavesBeforeOptionalLocationEnrichment(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{RawActivity: "file:///ride.fit"}
	reference := activity.Reference{RecordingID: uuid.New()}
	saved := false

	expectOutputs(env, source, reference.RecordingID.String())
	env.OnActivity(workflows.SaveActivity, mock.Anything, source, reference.RecordingID.String()).
		Return(reference, nil).Run(func(mock.Arguments) { saved = true }).Once()
	env.OnActivity(workflows.ResolveLocation, mock.Anything, source, reference).
		Return(temporal.NewNonRetryableApplicationError("offline", "Geocoder", nil)).
		Run(func(mock.Arguments) {
			if !saved {
				t.Error("place resolution must follow selection")
			}
		}).Once()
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

	for _, stage := range []string{
		workflows.CreateActivityDetail, workflows.CreateActivitySummary,
		workflows.CreateActivityRoute, workflows.CreateActivityViews,
	} {
		env.OnActivity(stage, mock.Anything, source, mock.Anything).Return(nil).Maybe()
	}

	env.OnActivity(workflows.SaveActivity, mock.Anything, source, mock.Anything).
		Return(activity.Reference{}, nil).Maybe()
	env.OnActivity(workflows.ResolveLocation, mock.Anything, source, mock.Anything).Return(nil).Maybe()

	env.ExecuteWorkflow(workflows.ActivityImport, source)

	require.Error(t, env.GetWorkflowError())

	for _, stage := range []string{
		workflows.CreateActivityDetail, workflows.CreateActivitySummary,
		workflows.CreateActivityRoute, workflows.CreateActivityViews,
		workflows.SaveActivity, workflows.ResolveLocation,
	} {
		env.AssertNotCalled(t, stage, mock.Anything, mock.Anything, mock.Anything)
	}

	env.AssertExpectations(t)
}

func TestSaveRetriesWithoutRepeatingOutputStages(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{RawActivity: "file:///ride.tcx"}
	reference := activity.Reference{RecordingID: uuid.New()}

	expectOutputs(env, source, reference.RecordingID.String())
	env.OnActivity(workflows.SaveActivity, mock.Anything, source, reference.RecordingID.String()).
		Return(activity.Reference{}, io.ErrUnexpectedEOF).Once()
	env.OnActivity(workflows.SaveActivity, mock.Anything, source, reference.RecordingID.String()).
		Return(reference, nil).Once()
	env.OnActivity(workflows.ResolveLocation, mock.Anything, source, reference).Return(nil).Once()
	env.ExecuteWorkflow(workflows.ActivityImport, source)

	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func TestOutputsRetryIndependentlyBeforeSelection(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{RawActivity: "file:///ride.gpx"}
	reference := activity.Reference{RecordingID: uuid.New()}
	id := reference.RecordingID.String()

	env.OnActivity(workflows.MatchActivitySegments, mock.Anything, reference).Return(nil).Once()

	var order []string

	env.OnActivity(workflows.CreateActivitySamples, mock.Anything, source).Return(id, nil).
		Run(func(mock.Arguments) { order = append(order, "samples") }).Once()

	for _, name := range []string{
		workflows.CreateActivityDetail, workflows.CreateActivitySummary,
		workflows.CreateActivityRoute, workflows.CreateActivityViews,
	} {
		if name == workflows.CreateActivitySummary {
			env.OnActivity(name, mock.Anything, source, id).Return(io.ErrUnexpectedEOF).Once()
		}

		env.OnActivity(name, mock.Anything, source, id).Return(nil).
			Run(func(mock.Arguments) { order = append(order, name) }).Once()
	}

	env.OnActivity(workflows.SaveActivity, mock.Anything, source, id).Return(reference, nil).
		Run(func(mock.Arguments) { order = append(order, "select") }).Once()
	env.OnActivity(workflows.ResolveLocation, mock.Anything, source, reference).Return(nil).Once()
	env.ExecuteWorkflow(workflows.ActivityImport, source)

	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, []string{
		"samples", workflows.CreateActivityDetail, workflows.CreateActivitySummary,
		workflows.CreateActivityRoute, workflows.CreateActivityViews, "select",
	}, order)
	env.AssertExpectations(t)
}
