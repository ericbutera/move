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

func mapRebuildEnvironment(t *testing.T) (*testsuite.TestWorkflowEnvironment, []activity.Reference) {
	t.Helper()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()

	steps := &ingestion.Activities{}
	for name, implementation := range map[string]any{workflows.ListSegmentActivities: steps.ListSegmentActivities, workflows.RebuildPreviewImage: steps.RebuildPreviewImage, workflows.CreateHeatmapContribution: steps.CreateHeatmapContribution} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	owner := uuid.New()
	references := []activity.Reference{{ID: uuid.New(), UserID: owner, RecordingID: uuid.New(), SHA256: "first"}, {ID: uuid.New(), UserID: owner, RecordingID: uuid.New(), SHA256: "second"}}
	env.OnActivity(workflows.ListSegmentActivities, mock.Anything, owner, uuid.Nil).Return(references, nil).Once()
	t.Cleanup(func() { env.AssertExpectations(t) })

	return env, references
}

func TestMapRebuildUsesSeparateActivitiesAndCompactSelectedReferences(t *testing.T) {
	t.Parallel()

	env, references := mapRebuildEnvironment(t)
	for _, reference := range references {
		env.OnActivity(workflows.CreateHeatmapContribution, mock.Anything, reference).Return(nil).Once()
		expectPreviewStage(env, reference, workflows.RebuildPreviewImage)
	}

	env.ExecuteWorkflow(workflows.RebuildMaps, references[0].UserID, uuid.Nil, 0)
	require.NoError(t, env.GetWorkflowError())
}

func TestMapRebuildFinishesOtherOutputsAfterPreviewFailure(t *testing.T) {
	t.Parallel()

	env, references := mapRebuildEnvironment(t)
	for _, reference := range references {
		env.OnActivity(workflows.CreateHeatmapContribution, mock.Anything, reference).Return(nil).Once()
	}

	env.OnActivity(workflows.RebuildPreviewImage, mock.Anything, references[0]).Return(temporal.NewNonRetryableApplicationError("renderer unavailable", "RenderFailed", nil)).Once()
	expectPreviewStage(env, references[1], workflows.RebuildPreviewImage)
	env.ExecuteWorkflow(workflows.RebuildMaps, references[0].UserID, uuid.Nil, 2)
	require.ErrorContains(t, env.GetWorkflowError(), "3 saved map outputs could not be rebuilt")
}
