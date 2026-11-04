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
		workflows.ListSegmentActivities:  steps.ListSegmentActivities,
		workflows.ListSegmentDefinitions: steps.ListSegmentDefinitions,
		workflows.MatchSegment:           steps.MatchSegment,
		workflows.CreateEffortViews:      steps.CreateEffortViews,
		workflows.CreateStandings:        steps.CreateStandings,
		workflows.CreateAchievements:     steps.CreateAchievements,
	} {
		env.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	return env
}

func TestSegmentRebuildPublishesOnceAfterHistorySettles(t *testing.T) {
	t.Parallel()

	for _, failed := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "partial-failure"}[failed], func(t *testing.T) {
			t.Parallel()

			env := segmentEnvironment()
			owner, id := uuid.New(), uuid.New()

			env.RegisterWorkflowWithOptions(workflows.SegmentRebuildPages,
				workflow.RegisterOptions{Name: workflows.SegmentRebuildPagesWorkflow})

			var failure error
			if failed {
				failure = temporal.NewNonRetryableApplicationError("bad ride", "MatchingFailed", nil)
			}

			events := []string{}

			env.OnWorkflow(workflows.SegmentRebuildPagesWorkflow, mock.Anything, owner, id, uuid.Nil).
				Return(failure).Run(func(mock.Arguments) { events = append(events, "facts") }).Once()
			env.OnActivity(workflows.CreateStandings, mock.Anything, owner, id).
				Return(nil).Run(func(mock.Arguments) { events = append(events, "standings") }).Once()
			env.OnActivity(workflows.CreateAchievements, mock.Anything, owner, id).
				Return(nil).Run(func(mock.Arguments) { events = append(events, "awards") }).Once()
			env.ExecuteWorkflow(workflows.SegmentRebuild, owner, id, uuid.Nil)
			require.Equal(t, failed, env.GetWorkflowError() != nil)
			require.Equal(t, []string{"facts", "standings", "awards"}, events)
			env.AssertExpectations(t)
		})
	}
}

func TestSegmentRebuildPagesContinueWithoutPublishingAggregates(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	owner, id := uuid.New(), uuid.New()

	references := make([]activity.Reference, 25)
	for i := range references {
		references[i] = activity.Reference{ID: uuid.New(), UserID: owner, RecordingID: uuid.New()}
		env.OnActivity(workflows.MatchSegment, mock.Anything, references[i], id).Return(nil).Once()
		env.OnActivity(workflows.CreateEffortViews, mock.Anything, references[i], id).Return(nil).Once()
	}

	env.OnActivity(workflows.ListSegmentActivities, mock.Anything, owner, uuid.Nil).Return(references, nil).Once()
	env.ExecuteWorkflow(workflows.SegmentRebuildPages, owner, id, uuid.Nil)

	var continuation *workflow.ContinueAsNewError
	require.ErrorAs(t, env.GetWorkflowError(), &continuation)

	var savedOwner, savedSegment, after uuid.UUID
	require.NoError(t,
		converter.GetDefaultDataConverter().FromPayloads(continuation.Input, &savedOwner, &savedSegment, &after))
	require.Equal(t, owner, savedOwner)
	require.Equal(t, id, savedSegment)
	require.Equal(t, references[24].ID, after)
	env.AssertNotCalled(t, workflows.CreateStandings, mock.Anything, mock.Anything, mock.Anything)
	env.AssertNotCalled(t, workflows.CreateAchievements, mock.Anything, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}

func TestSegmentMatchesOnlyWritesActivityFacts(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	reference := activity.Reference{ID: uuid.New(), UserID: uuid.New(), RecordingID: uuid.New()}
	id := uuid.New()
	env.OnActivity(workflows.ListSegmentDefinitions, mock.Anything, reference.UserID, uuid.Nil).
		Return([]uuid.UUID{id}, nil).Once()
	env.OnActivity(workflows.MatchSegment, mock.Anything, reference, id).Return(nil).Once()
	env.OnActivity(workflows.CreateEffortViews, mock.Anything, reference, id).Return(nil).Once()
	env.ExecuteWorkflow(workflows.SegmentMatches, reference, uuid.Nil)
	require.NoError(t, env.GetWorkflowError())
	env.AssertNotCalled(t, workflows.CreateStandings, mock.Anything, mock.Anything, mock.Anything)
	env.AssertNotCalled(t, workflows.CreateAchievements, mock.Anything, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}
