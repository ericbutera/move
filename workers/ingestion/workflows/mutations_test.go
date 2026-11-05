package workflows_test

import (
	"io"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func TestSportEditRetriesBeforeOneDurableAnalysisHandoff(t *testing.T) {
	t.Parallel()

	env := mutationEnvironment(t)
	owner, id := uuid.New(), uuid.New()
	request := models.UpdateActivityRequest{
		ID: id, Body: models.ActivityPatch{Sport: new(models.SportFilter(activity.SportRun))},
	}
	replacement := activity.Replacement{
		Source:   activity.Import{UserID: owner},
		Expected: activity.Reference{ID: id, UserID: owner, RecordingID: uuid.New()},
	}
	env.OnActivity(workflows.ApplyActivityEdit, mock.Anything, owner, request).
		Return(activity.Replacement{}, io.ErrUnexpectedEOF).Once()
	env.OnActivity(workflows.ApplyActivityEdit, mock.Anything, owner, request).Return(replacement, nil).Once()
	expectChildStarts(t, env, workflows.RebuildAnalysisWorkflow, 1)
	start := env.Now()
	env.ExecuteWorkflow(workflows.UpdateActivity, owner, request)
	require.NoError(t, env.GetWorkflowError())
	require.Less(t, env.Now().Sub(start), time.Hour)
}

func TestDeletionRetriesBeforeOneDurableFinalization(t *testing.T) {
	t.Parallel()

	env := mutationEnvironment(t)
	owner, id := uuid.New(), uuid.New()
	env.OnActivity(workflows.ApplyActivityDeletion, mock.Anything, owner, id).
		Return(io.ErrUnexpectedEOF).Once()
	env.OnActivity(workflows.ApplyActivityDeletion, mock.Anything, owner, id).Return(nil).Once()
	expectChildStarts(t, env, workflows.FinalizeImportWorkflow, 1)
	start := env.Now()
	env.ExecuteWorkflow(workflows.DeleteActivity, owner, id)
	require.NoError(t, env.GetWorkflowError())
	require.Less(t, env.Now().Sub(start), time.Hour)
}

func TestMissingActivityDoesNotStartFinalization(t *testing.T) {
	t.Parallel()

	env := mutationEnvironment(t)
	env.OnActivity(workflows.ApplyActivityDeletion, mock.Anything, mock.Anything, mock.Anything).
		Return(temporal.NewNonRetryableApplicationError("missing", workflows.ActivityNotFoundError, nil)).Once()
	expectChildStarts(t, env, workflows.FinalizeImportWorkflow, 0)
	env.ExecuteWorkflow(workflows.DeleteActivity, uuid.New(), uuid.New())
	require.Error(t, env.GetWorkflowError())
}

func mutationEnvironment(t *testing.T) *testsuite.TestWorkflowEnvironment {
	t.Helper()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	steps := &ingestion.Activities{}
	env.RegisterActivityWithOptions(steps.ApplyActivityEdit,
		sdkactivity.RegisterOptions{Name: workflows.ApplyActivityEdit})
	env.RegisterActivityWithOptions(steps.ApplyActivityDeletion,
		sdkactivity.RegisterOptions{Name: workflows.ApplyActivityDeletion})
	env.RegisterActivityWithOptions(steps.ApplySegmentDeletion,
		sdkactivity.RegisterOptions{Name: workflows.ApplySegmentDeletion})
	env.RegisterWorkflowWithOptions(delayedAchievementRefresh,
		workflow.RegisterOptions{Name: workflows.RefreshActivityAchievementsWorkflow})
	env.RegisterWorkflowWithOptions(delayedAchievementRefresh,
		workflow.RegisterOptions{Name: workflows.RefreshMatchingSummariesWorkflow})
	env.RegisterWorkflowWithOptions(delayedPresentation,
		workflow.RegisterOptions{Name: workflows.RebuildAnalysisWorkflow})
	env.RegisterWorkflowWithOptions(delayedFinalization,
		workflow.RegisterOptions{Name: workflows.FinalizeImportWorkflow})
	env.SetDetachedChildWait(false)
	t.Cleanup(func() { env.AssertExpectations(t) })

	return env
}

func delayedFinalization(ctx workflow.Context, _ uuid.UUID) error {
	return workflow.Sleep(ctx, time.Hour)
}

func expectChildStarts(t *testing.T, env *testsuite.TestWorkflowEnvironment, name string, expected int) {
	t.Helper()

	calls := 0

	env.SetOnChildWorkflowStartedListener(func(info *workflow.Info, _ workflow.Context, _ converter.EncodedValues) {
		assert.Equal(t, name, info.WorkflowType.Name)

		calls++
	})
	t.Cleanup(func() { require.Equal(t, expected, calls) })
}
