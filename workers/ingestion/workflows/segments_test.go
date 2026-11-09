package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func segmentEnvironment() *testsuite.TestWorkflowEnvironment {
	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()

	steps := &ingestion.Activities{}
	for name, implementation := range map[string]any{
		workflows.ListSegmentActivities:        steps.ListSegmentActivities,
		workflows.ListGlobalSegmentActivities:  steps.ListGlobalSegmentActivities,
		workflows.SetSegmentProcessing:         steps.SetSegmentProcessing,
		workflows.ApplySegmentReplacement:      steps.ApplySegmentReplacement,
		workflows.ListSegmentDefinitions:       steps.ListSegmentDefinitions,
		workflows.ListGlobalSegmentDefinitions: steps.ListGlobalSegmentDefinitions,
		workflows.MatchSegment:                 steps.MatchSegment,
		workflows.RematchSegment:               steps.RematchSegment,
		workflows.MatchActivitySegments:        steps.MatchActivitySegments,
		workflows.CreateActivityEffortViews:    steps.CreateActivityEffortViews,
		workflows.CreateEffortViews:            steps.CreateEffortViews,
		workflows.CreateSplitBests:             steps.CreateSplitBests,
		workflows.CreateOverallStandings:       steps.CreateOverallStandings,
		workflows.CreateStandings:              steps.CreateStandings,
		workflows.CreateAchievements:           steps.CreateAchievements,
		workflows.CreateActivityAchievements:   steps.CreateActivityAchievements,
		workflows.CreateMatchingSummaries:      steps.CreateMatchingSummaries,
		workflows.RecordMatchingFailure:        steps.RecordMatchingFailure,
	} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	env.RegisterWorkflowWithOptions(workflows.RefreshActivityAchievements,
		workflow.RegisterOptions{Name: workflows.RefreshActivityAchievementsWorkflow})

	env.RegisterWorkflowWithOptions(workflows.RefreshMatchingSummaries,
		workflow.RegisterOptions{Name: workflows.RefreshMatchingSummariesWorkflow})

	return env
}

func TestSegmentRebuildPublishesOnceAfterHistorySettles(t *testing.T) {
	t.Parallel()

	for _, item := range []struct {
		name            string
		failed, rematch bool
	}{{"success", false, false}, {"partial-failure", true, false}, {"explicit-rematch", false, true}} {
		failed := item.failed
		t.Run(item.name, func(t *testing.T) {
			t.Parallel()

			env := segmentEnvironment()
			reference := segmentRebuildReference()
			reference.Rematch = item.rematch
			owner, id := reference.UserID, reference.ID

			status := segment.ProcessingReady
			if failed {
				status = segment.ProcessingFailed
			}

			expectSegmentProcessing(env, reference, status)

			env.RegisterWorkflowWithOptions(workflows.SegmentRebuildPages,
				workflow.RegisterOptions{Name: workflows.SegmentRebuildPagesWorkflow})

			var failure error
			if failed {
				failure = temporal.NewNonRetryableApplicationError("bad ride", "MatchingFailed", nil)
			}

			events := []string{}

			env.OnWorkflow(workflows.SegmentRebuildPagesWorkflow, mock.Anything, owner, id, uuid.Nil, reference.Rematch).
				Return(failure).Run(func(mock.Arguments) { events = append(events, "facts") }).Once()
			env.OnActivity(workflows.CreateStandings, mock.Anything, owner, id).
				Return(nil).Run(func(mock.Arguments) { events = append(events, "standings") }).Once()
			env.OnActivity(workflows.CreateSplitBests, mock.Anything, owner, id).
				Return(nil).Run(func(mock.Arguments) { events = append(events, "splits") }).Once()
			env.OnActivity(workflows.CreateAchievements, mock.Anything, owner, id).
				Return(nil).Run(func(mock.Arguments) { events = append(events, "awards") }).Once()
			env.OnActivity(workflows.CreateOverallStandings, mock.Anything, id).Return(nil).Run(func(mock.Arguments) { events = append(events, "overall") }).Once()
			env.OnWorkflow(workflows.RefreshActivityAchievementsWorkflow, mock.Anything, owner, uuid.Nil).
				Return(nil).Run(func(mock.Arguments) { events = append(events, "highlights") }).Once()
			env.ExecuteWorkflow(workflows.SegmentRebuild, reference)
			require.Equal(t, failed, env.GetWorkflowError() != nil)
			require.Equal(t, []string{"facts", "standings", "splits", "awards", "overall", "highlights"}, events)
			env.AssertExpectations(t)
		})
	}
}

func TestSegmentRebuildPagesPublishRiderResultsBeforeContinuing(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	owner, id := uuid.New(), uuid.New()

	references := make([]activity.Reference, 25)
	for i := range references {
		references[i] = activity.Reference{ID: uuid.New(), UserID: uuid.New(), RecordingID: uuid.New()}
		env.OnActivity(workflows.MatchSegment, mock.Anything, references[i], id).Return(nil).Once()
		env.OnActivity(workflows.CreateEffortViews, mock.Anything, references[i], id).Return(nil).Once()
		env.OnActivity(workflows.CreateMatchingSummaries, mock.Anything, []activity.Reference{references[i]}).
			Return(nil).Twice()
		expectPersonalPublication(env, references[i].UserID, id)
		env.OnActivity(workflows.CreateActivityAchievements, mock.Anything, []activity.Reference{references[i]}).Return(nil).Once()
	}

	env.OnActivity(workflows.ListGlobalSegmentActivities, mock.Anything, uuid.Nil, id).Return(references, nil).Once()
	env.ExecuteWorkflow(workflows.SegmentRebuildPages, owner, id, uuid.Nil, false)

	var continuation *workflow.ContinueAsNewError
	require.ErrorAs(t, env.GetWorkflowError(), &continuation)

	var savedOwner, savedSegment, after uuid.UUID
	require.NoError(t,
		converter.GetDefaultDataConverter().FromPayloads(continuation.Input, &savedOwner, &savedSegment, &after))
	require.Equal(t, owner, savedOwner)
	require.Equal(t, id, savedSegment)
	require.Equal(t, references[24].ID, after)
	env.AssertNotCalled(t, workflows.CreateOverallStandings, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}

func TestSegmentMatchesLoadsEachStageOnceWithoutPublishingAggregates(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	reference := activity.Reference{ID: uuid.New(), UserID: uuid.New(), RecordingID: uuid.New()}
	events := []string{}

	env.OnActivity(workflows.MatchActivitySegments, mock.Anything, reference).
		Return(nil).Run(func(mock.Arguments) { events = append(events, "matches") }).Once()
	env.OnActivity(workflows.CreateActivityEffortViews, mock.Anything, reference).
		Return(nil).Run(func(mock.Arguments) { events = append(events, "views") }).Once()
	env.OnActivity(workflows.CreateMatchingSummaries, mock.Anything, []activity.Reference{reference}).
		Return(nil).Run(func(mock.Arguments) { events = append(events, "summary") }).Twice()
	env.ExecuteWorkflow(workflows.SegmentMatches, reference)
	require.NoError(t, env.GetWorkflowError())
	require.Equal(t, []string{"matches", "summary", "views", "summary"}, events)
	env.AssertNotCalled(t, workflows.CreateStandings, mock.Anything, mock.Anything, mock.Anything)
	env.AssertNotCalled(t, workflows.CreateAchievements, mock.Anything, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}

func TestSegmentMatchesStopsAfterFailedStage(t *testing.T) {
	t.Parallel()

	for _, stage := range []string{workflows.MatchActivitySegments, workflows.CreateActivityEffortViews} {
		t.Run(stage, func(t *testing.T) {
			t.Parallel()

			env := segmentEnvironment()

			reference := activity.Reference{ID: uuid.New(), UserID: uuid.New(), RecordingID: uuid.New()}
			if stage == workflows.CreateActivityEffortViews {
				env.OnActivity(workflows.MatchActivitySegments, mock.Anything, reference).Return(nil).Once()
			}

			count := 1
			if stage == workflows.CreateActivityEffortViews {
				count = 2
			}

			env.OnActivity(workflows.CreateMatchingSummaries, mock.Anything, []activity.Reference{reference}).
				Return(nil).Times(count)

			failure := temporal.NewNonRetryableApplicationError("invalid source", "AnalysisFailed", nil)
			env.OnActivity(stage, mock.Anything, reference).Return(failure).Once()
			env.ExecuteWorkflow(workflows.SegmentMatches, reference)
			require.ErrorContains(t, env.GetWorkflowError(), "invalid source")
			env.AssertExpectations(t)
		})
	}
}

func TestOverallPublicationFailureIsNotReportedAsSuccessfulFinalization(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	owner, id := uuid.New(), uuid.New()
	env.OnActivity(workflows.ListGlobalSegmentDefinitions, mock.Anything, uuid.Nil).Return([]uuid.UUID{id}, nil).Once()
	env.OnActivity(workflows.CreateStandings, mock.Anything, owner, id).Return(nil).Once()
	env.OnActivity(workflows.CreateSplitBests, mock.Anything, owner, id).Return(nil).Once()
	env.OnActivity(workflows.CreateAchievements, mock.Anything, owner, id).Return(nil).Once()
	env.OnActivity(workflows.CreateOverallStandings, mock.Anything, id).Return(temporal.NewNonRetryableApplicationError("global publication failed", "PublicationFailed", nil)).Once()
	env.ExecuteWorkflow(workflows.RefreshSegments, owner, uuid.Nil)
	require.ErrorContains(t, env.GetWorkflowError(), "global publication failed")
	env.AssertExpectations(t)
}
