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
