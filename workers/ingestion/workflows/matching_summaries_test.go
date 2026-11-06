package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
)

func TestMatchingSummaryRefreshBatchesSelectedHistory(t *testing.T) {
	t.Parallel()
	assertSelectedHistoryPublication(t, workflows.RefreshMatchingSummariesWorkflow, workflows.CreateMatchingSummaries)
}

func TestMatchingSummaryFailureStopsPlaybackGeneration(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	reference := activity.Reference{ID: uuid.New(), UserID: uuid.New(), RecordingID: uuid.New()}
	env.OnActivity(workflows.MatchActivitySegments, mock.Anything, reference).Return(nil).Once()
	env.OnActivity(workflows.CreateMatchingSummaries, mock.Anything, []activity.Reference{reference}).
		Return(temporal.NewNonRetryableApplicationError("summary failed", "Unavailable", nil)).Once()
	env.ExecuteWorkflow(workflows.SegmentMatches, reference)
	require.ErrorContains(t, env.GetWorkflowError(), "summary failed")
	env.AssertExpectations(t)
}

func TestTargetedMatchingFailurePublishesPartialStateAndRecordsFailure(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	reference := activity.Reference{ID: uuid.New(), UserID: uuid.New(), RecordingID: uuid.New()}
	id := uuid.New()

	env.OnActivity(workflows.ListSegmentActivities, mock.Anything, reference.UserID, uuid.Nil).
		Return([]activity.Reference{reference}, nil).Once()
	env.OnActivity(workflows.MatchSegment, mock.Anything, reference, id).
		Return(temporal.NewNonRetryableApplicationError("matching failed", "Unavailable", nil)).Once()
	env.OnActivity(workflows.CreateMatchingSummaries, mock.Anything, []activity.Reference{reference}).Return(nil).Once()
	env.OnActivity(workflows.RecordMatchingFailure, mock.Anything, reference,
		"This analysis could not be completed. Rebuild it to try again.").Return(nil).Once()
	env.ExecuteWorkflow(workflows.SegmentRebuildPages, reference.UserID, id, uuid.Nil, false)
	require.ErrorContains(t, env.GetWorkflowError(), "matching failed")
	env.AssertExpectations(t)
}
