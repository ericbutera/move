package workflows_test

import (
	"strconv"
	"testing"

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

func userAchievementEnvironment() *testsuite.TestWorkflowEnvironment {
	env := segmentEnvironment()
	steps := &ingestion.Activities{}
	env.RegisterActivityWithOptions(steps.RebuildEarnedAchievements, sdkactivity.RegisterOptions{Name: workflows.RebuildEarnedAchievements})
	env.RegisterActivityWithOptions(steps.ClearUserAchievementHighlights, sdkactivity.RegisterOptions{Name: workflows.ClearUserAchievementHighlights})
	env.RegisterWorkflowWithOptions(workflows.RebuildUserAchievements, workflow.RegisterOptions{Name: workflows.RebuildUserAchievementsWorkflow})

	return env
}

func TestUserAchievementRepairPagesOwnedDefinitionsBeforeRepublishing(t *testing.T) {
	t.Parallel()

	for _, count := range []int{0, 2, 25} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			t.Parallel()

			env := userAchievementEnvironment()
			owner := uuid.New()
			ids, actual, expected := make([]uuid.UUID, count), []string{}, []string{}

			for index := range ids {
				ids[index] = uuid.New()
				expected = append(expected, ids[index].String())
				env.OnActivity(workflows.RebuildEarnedAchievements, mock.Anything, owner, ids[index]).Run(func(args mock.Arguments) {
					id, ok := args.Get(2).(uuid.UUID)
					require.True(t, ok)

					actual = append(actual, id.String())
				}).Return(nil).Once()
			}

			env.OnActivity(workflows.ListSegmentDefinitions, mock.Anything, owner, uuid.Nil).Return(ids, nil).Once()

			if count < 25 {
				expected = append(expected, "clear", "publish")

				env.OnActivity(workflows.ClearUserAchievementHighlights, mock.Anything, owner).Run(func(mock.Arguments) { actual = append(actual, "clear") }).Return(nil).Once()
				env.OnWorkflow(workflows.RefreshActivityAchievementsWorkflow, mock.Anything, owner, uuid.Nil).Run(func(mock.Arguments) { actual = append(actual, "publish") }).Return(nil).Once()
			}

			env.ExecuteWorkflow(workflows.RebuildUserAchievementsWorkflow, owner, uuid.Nil)

			if count == 25 {
				var continuation *workflow.ContinueAsNewError
				require.ErrorAs(t, env.GetWorkflowError(), &continuation)

				var savedOwner, after uuid.UUID
				require.NoError(t, converter.GetDefaultDataConverter().FromPayloads(continuation.Input, &savedOwner, &after))
				require.Equal(t, owner, savedOwner)
				require.Equal(t, ids[24], after)
			} else {
				require.NoError(t, env.GetWorkflowError())
			}

			require.Equal(t, expected, actual)
			env.AssertNotCalled(t, workflows.CreateStandings, mock.Anything, mock.Anything, mock.Anything)
			env.AssertNotCalled(t, workflows.MatchActivitySegments, mock.Anything, mock.Anything)
			env.AssertExpectations(t)
		})
	}
}

func TestFailedAchievementRepairKeepsExistingHighlights(t *testing.T) {
	t.Parallel()

	env := userAchievementEnvironment()
	owner, first, second := uuid.New(), uuid.New(), uuid.New()

	env.OnActivity(workflows.ListSegmentDefinitions, mock.Anything, owner, uuid.Nil).Return([]uuid.UUID{first, second}, nil).Once()
	env.OnActivity(workflows.RebuildEarnedAchievements, mock.Anything, owner, first).Return(nil).Once()
	env.OnActivity(workflows.RebuildEarnedAchievements, mock.Anything, owner, second).Return(temporal.NewNonRetryableApplicationError("fixture failed", "Fixture", nil)).Once()

	env.ExecuteWorkflow(workflows.RebuildUserAchievementsWorkflow, owner, uuid.Nil)
	require.ErrorContains(t, env.GetWorkflowError(), "fixture failed")
	env.AssertNotCalled(t, workflows.ClearUserAchievementHighlights, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}

func TestUserAchievementRepairRejectsAnEmptyOwner(t *testing.T) {
	t.Parallel()

	env := userAchievementEnvironment()

	env.ExecuteWorkflow(workflows.RebuildUserAchievementsWorkflow, uuid.Nil, uuid.Nil)

	var failure *temporal.ApplicationError
	require.ErrorAs(t, env.GetWorkflowError(), &failure)
	require.True(t, failure.NonRetryable())
	env.AssertNotCalled(t, workflows.ListSegmentDefinitions, mock.Anything, mock.Anything, mock.Anything)
}
