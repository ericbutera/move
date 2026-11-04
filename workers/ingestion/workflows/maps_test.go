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
	"go.temporal.io/sdk/testsuite"
)

func TestMapRebuildUsesSeparateActivitiesAndCompactSelectedReferences(t *testing.T) {
	t.Parallel()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()

	steps := &ingestion.Activities{}
	for name, implementation := range map[string]any{
		workflows.ListSegmentActivities:     steps.ListSegmentActivities,
		workflows.CreatePreviewImage:        steps.CreatePreviewImage,
		workflows.CreateHeatmapContribution: steps.CreateHeatmapContribution,
	} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	owner := uuid.New()
	reference := activity.Reference{ID: uuid.New(), UserID: owner, RecordingID: uuid.New(), SHA256: "saved-checksum"}
	env.OnActivity(workflows.ListSegmentActivities, mock.Anything, owner, uuid.Nil).
		Return([]activity.Reference{reference}, nil).Once()
	env.OnActivity(workflows.CreateHeatmapContribution, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.CreatePreviewImage, mock.Anything, reference).Return(nil).Once()
	env.ExecuteWorkflow(workflows.RebuildMaps, owner, uuid.Nil)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}
