package workflows_test

import (
	"fmt"
	"testing"
	"time"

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

func userReprocessItem(workflow.Context, activity.Replacement) error { return nil }
func userReprocessFinalizer(workflow.Context, uuid.UUID) error       { return nil }

func userReprocessEnvironment() (*testsuite.TestWorkflowEnvironment, activity.UserReprocessSummary) {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	steps := &ingestion.Activities{}
	env.RegisterActivityWithOptions(steps.ListUserReprocessActivities, sdkactivity.RegisterOptions{Name: workflows.ListUserReprocessActivities})
	env.RegisterActivityWithOptions(steps.PrepareUserReprocess, sdkactivity.RegisterOptions{Name: workflows.PrepareUserReprocess})
	env.RegisterWorkflowWithOptions(userReprocessItem, workflow.RegisterOptions{Name: workflows.ReprocessUserActivityWorkflow})
	env.RegisterWorkflowWithOptions(userReprocessFinalizer, workflow.RegisterOptions{Name: workflows.FinalizeImportWorkflow})

	state := activity.UserReprocessSummary{Scope: activity.UserReprocessScope{
		UserID: uuid.New(), RequestedBy: uuid.New(), Before: time.Date(2026, time.November, 7, 0, 0, 0, 0, time.UTC), Total: 2,
	}}

	return env, state
}

func userReference(owner uuid.UUID, index int) activity.Reference {
	return activity.Reference{UserID: owner, ID: uuid.MustParse(fmt.Sprintf("00000000-0000-4000-8000-%012d", index)), RecordingID: uuid.New()}
}

func expectUserReprocessing(env *testsuite.TestWorkflowEnvironment, reference activity.Reference, failure error) {
	replacement := activity.Replacement{Expected: reference, Source: activity.Import{UserID: reference.UserID}, RecordingID: uuid.New()}
	env.OnActivity(workflows.PrepareUserReprocess, mock.Anything, reference).Return(replacement, nil).Once()
	env.OnWorkflow(workflows.ReprocessUserActivityWorkflow, mock.Anything, replacement).Return(failure).Once()
}

func TestAccountReprocessingSettlesFailuresAndPublishesOnce(t *testing.T) {
	t.Parallel()

	env, state := userReprocessEnvironment()
	references := []activity.Reference{userReference(state.Scope.UserID, 1), userReference(state.Scope.UserID, 2)}
	env.OnActivity(workflows.ListUserReprocessActivities, mock.Anything, state.Scope, uuid.Nil).Return(references, nil).Once()
	expectUserReprocessing(env, references[0], temporal.NewNonRetryableApplicationError("bad original", "InvalidRecording", nil))
	expectUserReprocessing(env, references[1], nil)
	env.OnWorkflow(workflows.FinalizeImportWorkflow, mock.Anything, state.Scope.UserID).Return(nil).Once()
	env.ExecuteWorkflow(workflows.ReprocessUserActivities, state, uuid.Nil)

	var failure *temporal.ApplicationError
	require.ErrorAs(t, env.GetWorkflowError(), &failure)

	var result activity.UserReprocessSummary
	require.NoError(t, failure.Details(&result))
	require.Equal(t, 1, result.Result.Processed)
	require.Equal(t, 1, result.Result.Failed)
	require.Len(t, result.Result.Errors, 1)
	require.Equal(t, references[0].ID, result.Result.Errors[0].ActivityID)
	require.Equal(t, "finished", result.Result.Phase)
	env.AssertExpectations(t)
}

func TestAccountReprocessingContinuesWithoutIntermediatePublication(t *testing.T) {
	t.Parallel()

	env, state := userReprocessEnvironment()
	state.Scope.Total = 26

	references := make([]activity.Reference, 25)
	for index := range references {
		references[index] = userReference(state.Scope.UserID, index+1)
		expectUserReprocessing(env, references[index], nil)
	}

	env.OnActivity(workflows.ListUserReprocessActivities, mock.Anything, state.Scope, uuid.Nil).Return(references, nil).Once()
	env.ExecuteWorkflow(workflows.ReprocessUserActivities, state, uuid.Nil)

	var continuation *workflow.ContinueAsNewError
	require.ErrorAs(t, env.GetWorkflowError(), &continuation)
	env.AssertNotCalled(t, "workflow."+workflows.FinalizeImportWorkflow, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}

func TestFinalAccountPageRetainsCountsAndSkipsDeletedActivities(t *testing.T) {
	t.Parallel()

	env, state := userReprocessEnvironment()
	state.Scope.Total = 27
	state.Result.Processed = 25
	after := userReference(state.Scope.UserID, 25).ID
	reference := userReference(state.Scope.UserID, 26)
	env.OnActivity(workflows.ListUserReprocessActivities, mock.Anything, state.Scope, after).Return([]activity.Reference{reference}, nil).Once()
	expectUserReprocessing(env, reference, nil)
	env.OnWorkflow(workflows.FinalizeImportWorkflow, mock.Anything, state.Scope.UserID).Return(nil).Once()
	env.ExecuteWorkflow(workflows.ReprocessUserActivities, state, after)
	require.NoError(t, env.GetWorkflowError())

	var result activity.UserReprocessSummary
	require.NoError(t, env.GetWorkflowResult(&result))
	require.Equal(t, 26, result.Result.Processed)
	require.Equal(t, 1, result.Result.Skipped)
	env.AssertExpectations(t)
}

func TestAccountReprocessingRejectsForeignOwnerPages(t *testing.T) {
	t.Parallel()

	env, state := userReprocessEnvironment()
	env.OnActivity(workflows.ListUserReprocessActivities, mock.Anything, state.Scope, uuid.Nil).
		Return([]activity.Reference{userReference(uuid.New(), 1)}, nil).Once()
	env.ExecuteWorkflow(workflows.ReprocessUserActivities, state, uuid.Nil)
	require.ErrorContains(t, env.GetWorkflowError(), "Invalid account reprocessing scope")
	env.AssertExpectations(t)
}

func TestAccountItemWaitsForPresentationFailuresWithoutFinalizing(t *testing.T) {
	t.Parallel()

	env := environment()
	replacement := activity.Replacement{Source: activity.Import{UserID: uuid.New()}, RecordingID: uuid.New()}
	reference := activity.Reference{UserID: replacement.Source.UserID, RecordingID: replacement.RecordingID}
	expectReplacementOutputs(env, replacement, reference)
	expectActivityFacts(env, reference)
	env.OnWorkflow(workflows.EnrichWorkflow, mock.Anything, replacement.Source, reference).
		Return(temporal.NewNonRetryableApplicationError("preview failed", "PresentationFailed", nil)).After(time.Second).Once()
	env.ExecuteWorkflow(workflows.ReprocessUserActivity, replacement)
	require.ErrorContains(t, env.GetWorkflowError(), "preview failed")
	env.AssertExpectations(t)
}

func TestAccountReprocessingQueryReportsSettledProgress(t *testing.T) {
	t.Parallel()

	env, state := userReprocessEnvironment()
	references := []activity.Reference{userReference(state.Scope.UserID, 1), userReference(state.Scope.UserID, 2)}
	env.OnActivity(workflows.ListUserReprocessActivities, mock.Anything, state.Scope, uuid.Nil).Return(references, nil).Once()
	expectUserReprocessing(env, references[0], nil)
	replacement := activity.Replacement{Expected: references[1]}
	env.OnActivity(workflows.PrepareUserReprocess, mock.Anything, references[1]).Return(replacement, nil).Once()
	env.OnWorkflow(workflows.ReprocessUserActivityWorkflow, mock.Anything, replacement).Return(nil).After(2 * time.Second).Once()
	env.OnWorkflow(workflows.FinalizeImportWorkflow, mock.Anything, state.Scope.UserID).Return(nil).Once()
	env.RegisterDelayedCallback(func() {
		value, err := env.QueryWorkflow(workflows.UserReprocessProgressQuery)
		require.NoError(t, err)

		var progress activity.UserReprocessSummary
		require.NoError(t, value.Get(&progress))
		require.Equal(t, 1, progress.Result.Processed)
		require.Equal(t, state.Scope, progress.Scope)
	}, time.Second)
	env.ExecuteWorkflow(workflows.ReprocessUserActivities, state, uuid.Nil)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}
