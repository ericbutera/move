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
	"go.temporal.io/sdk/workflow"
)

func TestChartFailureRemainsVisibleWithoutPreventingMatching(t *testing.T) {
	t.Parallel()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()

	steps := &ingestion.Activities{}
	for name, implementation := range map[string]any{
		workflows.CreatePreviewImage:        steps.CreatePreviewImage,
		workflows.CreateHeatmapContribution: steps.CreateHeatmapContribution,
		workflows.CreateActivityViews:       steps.CreateActivityViews,
		workflows.RecordViewFailure:         steps.RecordViewFailure,
		workflows.RecordMatchingFailure:     steps.RecordMatchingFailure,
		workflows.ResolveLocation:           steps.ResolveLocation,
	} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	env.RegisterWorkflowWithOptions(workflows.SegmentMatches,
		workflow.RegisterOptions{Name: workflows.SegmentMatchesWorkflow})

	source := activity.Import{UserID: uuid.New()}
	reference := activity.Reference{UserID: source.UserID, ID: uuid.New(), RecordingID: uuid.New()}
	env.OnActivity(workflows.CreatePreviewImage, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.CreateHeatmapContribution, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.CreateActivityViews, mock.Anything, source, reference.RecordingID.String()).
		Return(temporal.NewNonRetryableApplicationError("bad views", "InvalidRecording", nil)).Once()
	env.OnActivity(workflows.RecordViewFailure,
		mock.Anything, reference, mock.MatchedBy(func(message string) bool { return message != "" })).Return(nil).Once()
	env.OnWorkflow(workflows.SegmentMatchesWorkflow, mock.Anything, reference, uuid.Nil).Return(nil).Once()
	env.OnActivity(workflows.RecordMatchingFailure, mock.Anything, reference, "").Return(nil).Once()
	env.OnActivity(workflows.ResolveLocation, mock.Anything, source, reference).Return(nil).Once()
	env.ExecuteWorkflow(workflows.EnrichActivity, source, reference)
	require.Error(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}
