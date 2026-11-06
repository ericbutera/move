package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestExplicitRematchUsesTheRecomputeStage(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	reference := activity.Reference{ID: uuid.New(), UserID: uuid.New(), RecordingID: uuid.New()}
	id := uuid.New()

	env.OnActivity(workflows.ListSegmentActivities, mock.Anything, reference.UserID, uuid.Nil).Return([]activity.Reference{reference}, nil).Once()
	env.OnActivity(workflows.RematchSegment, mock.Anything, reference, id).Return(nil).Once()
	env.OnActivity(workflows.CreateEffortViews, mock.Anything, reference, id).Return(nil).Once()
	env.OnActivity(workflows.CreateMatchingSummaries, mock.Anything, []activity.Reference{reference}).Return(nil).Twice()
	env.ExecuteWorkflow(workflows.SegmentRebuildPages, reference.UserID, id, uuid.Nil, true)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}
