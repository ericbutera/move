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

func TestSegmentRebuildProcessesSavedHistoryAndPropagatesMatchingFailure(t *testing.T) {
	t.Parallel()

	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "matching failure"}[fail], func(t *testing.T) {
			t.Parallel()

			var suite testsuite.WorkflowTestSuite

			env := suite.NewTestWorkflowEnvironment()
			steps := &ingestion.Activities{}
			env.RegisterActivityWithOptions(steps.ListSegmentActivities,
				sdkactivity.RegisterOptions{Name: workflows.ListSegmentActivities})
			env.RegisterActivityWithOptions(steps.MatchActivitySegments,
				sdkactivity.RegisterOptions{Name: workflows.MatchActivitySegments})

			owner := uuid.New()
			reference := activity.Reference{UserID: owner, ID: uuid.New(), RecordingID: uuid.New()}
			env.OnActivity(workflows.ListSegmentActivities, mock.Anything, owner, uuid.Nil).
				Return([]activity.Reference{reference}, nil).Once()

			var failure error
			if fail {
				failure = temporal.NewNonRetryableApplicationError("bad saved edges", "InvalidRecording", nil)
			}

			env.OnActivity(workflows.MatchActivitySegments, mock.Anything, reference).Return(failure).Once()
			env.ExecuteWorkflow(workflows.SegmentRebuild, owner, uuid.Nil)

			if fail {
				require.Error(t, env.GetWorkflowError())
			} else {
				require.NoError(t, env.GetWorkflowError())
			}

			env.AssertExpectations(t)
		})
	}
}

func TestViewFailurePreventsSelectionAndSegmentMatching(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{RawActivity: "file:///ride.fit"}
	id := uuid.NewString()
	env.OnActivity(workflows.CreateActivitySamples, mock.Anything, source).Return(id, nil).Once()

	for _, stage := range []string{
		workflows.CreateActivityDetail, workflows.CreateActivitySummary,
		workflows.CreateActivityRoute,
	} {
		env.OnActivity(stage, mock.Anything, source, id).Return(nil).Once()
	}

	env.OnActivity(workflows.CreateActivityViews, mock.Anything, source, id).
		Return(temporal.NewNonRetryableApplicationError("invalid view", "InvalidRecording", nil)).Once()
	env.ExecuteWorkflow(workflows.ActivityImport, source)
	require.Error(t, env.GetWorkflowError())
	env.AssertNotCalled(t, workflows.SaveActivity, mock.Anything, mock.Anything, mock.Anything)
	env.AssertNotCalled(t, workflows.MatchActivitySegments, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}
