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

func TestSegmentRebuildTargetsOnlyTheRequestedDefinition(t *testing.T) {
	t.Parallel()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	steps := &ingestion.Activities{}
	env.RegisterActivityWithOptions(steps.ListSegmentActivities,
		sdkactivity.RegisterOptions{Name: workflows.ListSegmentActivities})
	env.RegisterActivityWithOptions(steps.MatchSegment, sdkactivity.RegisterOptions{Name: workflows.MatchSegment})

	owner, id := uuid.New(), uuid.New()
	reference := activity.Reference{ID: uuid.New(), UserID: owner, RecordingID: uuid.New()}
	registerSegmentViews(env, steps, reference, id)

	env.OnActivity(workflows.ListSegmentActivities,
		mock.Anything, owner, uuid.Nil).Return([]activity.Reference{reference}, nil).Once()
	env.OnActivity(workflows.MatchSegment, mock.Anything, reference, id).Return(nil).Once()
	env.ExecuteWorkflow(workflows.SegmentRebuild, owner, id, uuid.Nil)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func TestOptionalAnalysisFailureDoesNotFailSourcePublication(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{UserID: uuid.New(), RawActivity: "file:///ride.fit"}
	reference := activity.Reference{ID: uuid.New(), UserID: source.UserID, RecordingID: uuid.New()}
	expectOutputs(env, source, reference.RecordingID.String())
	env.OnActivity(workflows.SaveActivity,
		mock.Anything, source, reference.RecordingID.String()).Return(reference, nil).Once()
	env.OnWorkflow(workflows.PostImportWorkflow, mock.Anything, source, reference).
		Return(temporal.NewNonRetryableApplicationError("matching failed", "InvalidRecording", nil)).Once()
	env.ExecuteWorkflow(workflows.ActivityImport, source)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func registerSegmentViews(env *testsuite.TestWorkflowEnvironment, steps *ingestion.Activities,
	reference activity.Reference, id uuid.UUID,
) {
	for name, implementation := range map[string]any{
		workflows.CreateEffortViews:  steps.CreateEffortViews,
		workflows.CreateStandings:    steps.CreateStandings,
		workflows.CreateAchievements: steps.CreateAchievements,
	} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	env.OnActivity(workflows.CreateEffortViews, mock.Anything, reference, id).Return(nil).Once()
	env.OnActivity(workflows.CreateStandings, mock.Anything, reference.UserID, id).Return(nil).Once()
	env.OnActivity(workflows.CreateAchievements, mock.Anything, reference.UserID, id).Return(nil).Once()
}
