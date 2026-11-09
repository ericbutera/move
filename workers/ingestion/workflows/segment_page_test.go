package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/testsuite"
)

func TestSegmentHistoryPagePublishesEachRiderOnce(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	creator, rider, id := uuid.New(), uuid.New(), uuid.New()
	references := []activity.Reference{
		{ID: uuid.New(), UserID: rider, RecordingID: uuid.New()},
		{ID: uuid.New(), UserID: creator, RecordingID: uuid.New()},
		{ID: uuid.New(), UserID: rider, RecordingID: uuid.New()},
	}
	env.OnActivity(workflows.ListGlobalSegmentActivities, mock.Anything, uuid.Nil, id).Return(references, nil).Once()

	for _, reference := range references {
		env.OnActivity(workflows.MatchSegment, mock.Anything, reference, id).Return(nil).Once()
		env.OnActivity(workflows.CreateEffortViews, mock.Anything, reference, id).Return(nil).Once()
		env.OnActivity(workflows.CreateMatchingSummaries, mock.Anything, []activity.Reference{reference}).Return(nil).Twice()
	}

	expectPersonalPublication(env, rider, id)
	expectPersonalPublication(env, creator, id)
	env.OnActivity(workflows.CreateActivityAchievements, mock.Anything, []activity.Reference{references[0], references[2]}).Return(nil).Once()
	env.OnActivity(workflows.CreateActivityAchievements, mock.Anything, []activity.Reference{references[1]}).Return(nil).Once()
	env.ExecuteWorkflow(workflows.SegmentRebuildPages, creator, id, uuid.Nil, false)

	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func expectPersonalPublication(env *testsuite.TestWorkflowEnvironment, owner, id uuid.UUID) {
	for _, name := range []string{workflows.CreateStandings, workflows.CreateSplitBests, workflows.CreateAchievements} {
		env.OnActivity(name, mock.Anything, owner, id).Return(nil).Once()
	}
}
