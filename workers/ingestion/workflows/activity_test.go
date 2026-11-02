package workflows_test

import (
	"io"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
)

func environment() *testsuite.TestWorkflowEnvironment {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	steps := &ingestion.Activities{}
	env.RegisterActivityWithOptions(steps.LoadFIT, sdkactivity.RegisterOptions{Name: workflows.LoadFITActivity})
	env.RegisterActivityWithOptions(steps.LoadGPX, sdkactivity.RegisterOptions{Name: workflows.LoadGPXActivity})
	env.RegisterActivityWithOptions(steps.LoadTCX, sdkactivity.RegisterOptions{Name: workflows.LoadTCXActivity})
	env.RegisterActivityWithOptions(steps.SaveActivity, sdkactivity.RegisterOptions{Name: workflows.SaveActivity})
	env.RegisterActivityWithOptions(steps.ResolveLocation, sdkactivity.RegisterOptions{Name: workflows.ResolveLocation})

	return env
}

func TestImportSavesBeforeLocation(t *testing.T) {
	t.Parallel()

	for extension, loader := range map[string]string{
		".fit": workflows.LoadFITActivity,
		".gpx": workflows.LoadGPXActivity,
		".tcx": workflows.LoadTCXActivity,
	} {
		t.Run(extension, func(t *testing.T) {
			t.Parallel()

			env := environment()
			source := activity.Import{RawActivity: "file:///ride" + extension}
			reference := activity.Reference{RecordingID: uuid.New()}
			loaded, saved := false, false

			env.OnActivity(loader,
				mock.Anything,
				source).
				Return(reference.RecordingID.String(),
					nil).
				Run(func(mock.Arguments) { loaded = true }).
				Once()
			env.OnActivity(workflows.SaveActivity, mock.Anything, source, reference.RecordingID.String()).Return(reference, nil).
				Run(func(mock.Arguments) {
					if !loaded {
						t.Error("save preceded load")
					}

					saved = true
				}).Once()
			env.OnActivity(workflows.ResolveLocation, mock.Anything, source, reference).
				Return(temporal.NewNonRetryableApplicationError("offline", "Geocoder", nil)).
				Run(func(mock.Arguments) {
					if !saved {
						t.Error("location preceded save")
					}
				}).Once()
			env.ExecuteWorkflow(workflows.ActivityImport, source)

			if err := env.GetWorkflowError(); err != nil {
				t.Fatalf("place outage invalidated saved activity: %v", err)
			}

			env.AssertExpectations(t)
		})
	}
}

func TestLoadFailurePreventsSave(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{RawActivity: "file:///ride.gpx"}
	env.OnActivity(workflows.LoadGPXActivity, mock.Anything, source).
		Return("", temporal.NewNonRetryableApplicationError("invalid file", "InvalidRecording", nil)).Once()
	env.ExecuteWorkflow(workflows.ActivityImport, source)

	if err := env.GetWorkflowError(); err == nil {
		t.Fatal("expected invalid recording failure")
	}

	env.AssertNotCalled(t, workflows.SaveActivity, mock.Anything, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}

func TestSaveRetriesWithoutReload(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{RawActivity: "file:///ride.tcx"}
	reference := activity.Reference{RecordingID: uuid.New()}
	env.OnActivity(workflows.LoadTCXActivity, mock.Anything, source).Return(reference.RecordingID.String(), nil).Once()
	env.OnActivity(workflows.SaveActivity,
		mock.Anything,
		source,
		reference.RecordingID.String()).
		Return(activity.Reference{},
			io.ErrUnexpectedEOF).
		Once()
	env.OnActivity(workflows.SaveActivity, mock.Anything, source, reference.RecordingID.String()).
		Return(reference, nil).Once()
	env.OnActivity(workflows.ResolveLocation, mock.Anything, source, reference).Return(nil).Once()
	env.ExecuteWorkflow(workflows.ActivityImport, source)

	if err := env.GetWorkflowError(); err != nil {
		t.Fatal(err)
	}

	env.AssertExpectations(t)
}
