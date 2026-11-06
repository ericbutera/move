package workflows_test

import (
	"strconv"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/workflow"
)

func TestActivityAchievementPublicationBatchesSelectedHistory(t *testing.T) {
	t.Parallel()
	assertSelectedHistoryPublication(t,
		workflows.RefreshActivityAchievementsWorkflow, workflows.CreateActivityAchievements)
}

func assertSelectedHistoryPublication(t *testing.T, name, stage string) {
	t.Helper()

	for _, count := range []int{0, 2, 25} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			t.Parallel()

			env := segmentEnvironment()
			owner := uuid.New()
			references := make([]activity.Reference, count)

			for index := range references {
				references[index] = activity.Reference{ID: uuid.New(), UserID: owner, RecordingID: uuid.New()}
			}

			env.OnActivity(workflows.ListSegmentActivities, mock.Anything, owner, uuid.Nil).Return(references, nil).Once()

			if count > 0 {
				env.OnActivity(stage, mock.Anything, references).Return(nil).Once()
			}

			env.ExecuteWorkflow(name, owner, uuid.Nil)

			if count == 25 {
				var continuation *workflow.ContinueAsNewError
				require.ErrorAs(t, env.GetWorkflowError(), &continuation)

				var savedOwner, after uuid.UUID
				require.NoError(t, converter.GetDefaultDataConverter().FromPayloads(continuation.Input, &savedOwner, &after))
				require.Equal(t, owner, savedOwner)
				require.Equal(t, references[24].ID, after)
			} else {
				require.NoError(t, env.GetWorkflowError())
			}

			env.AssertNotCalled(t, workflows.CreateStandings, mock.Anything, mock.Anything, mock.Anything)
			env.AssertExpectations(t)
		})
	}
}

func TestSegmentPublicationRefreshesActivitySummariesOnlyAfterTheLastPage(t *testing.T) {
	t.Parallel()

	for _, count := range []int{0, 2, 25} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			t.Parallel()

			env := segmentEnvironment()
			owner := uuid.New()
			ids := make([]uuid.UUID, count)

			for index := range ids {
				ids[index] = uuid.New()
				env.OnActivity(workflows.CreateStandings, mock.Anything, owner, ids[index]).Return(nil).Once()
				env.OnActivity(workflows.CreateOverallStandings, mock.Anything, ids[index]).Return(nil).Once()
				env.OnActivity(workflows.CreateSplitBests, mock.Anything, owner, ids[index]).Return(nil).Once()
				env.OnActivity(workflows.CreateAchievements, mock.Anything, owner, ids[index]).Return(nil).Once()
			}

			env.OnActivity(workflows.ListGlobalSegmentDefinitions, mock.Anything, uuid.Nil).Return(ids, nil).Once()

			if count < 25 {
				env.OnWorkflow(workflows.RefreshActivityAchievementsWorkflow, mock.Anything, owner, uuid.Nil).Return(nil).Once()
			}

			env.ExecuteWorkflow(workflows.RefreshSegments, owner, uuid.Nil)

			if count == 25 {
				var continuation *workflow.ContinueAsNewError
				require.ErrorAs(t, env.GetWorkflowError(), &continuation)
			} else {
				require.NoError(t, env.GetWorkflowError())
			}

			env.AssertExpectations(t)
		})
	}
}
