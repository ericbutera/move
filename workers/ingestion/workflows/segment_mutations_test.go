package workflows_test

import (
	"io"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func TestSegmentDeletionRetriesBeforeOneDurableSummaryRefresh(t *testing.T) {
	t.Parallel()

	env := mutationEnvironment(t)
	reference := segment.Reference{ID: uuid.New(), UserID: uuid.New(), CreatedAt: env.Now().UTC()}
	env.OnActivity(workflows.ApplySegmentDeletion, mock.Anything, reference).Return(io.ErrUnexpectedEOF).Once()
	env.OnActivity(workflows.ApplySegmentDeletion, mock.Anything, reference).Return(nil).Once()

	started := []string{}

	env.SetOnChildWorkflowStartedListener(func(info *workflow.Info, _ workflow.Context, values converter.EncodedValues) {
		var owner, after uuid.UUID
		require.NoError(t, values.Get(&owner, &after))
		require.Equal(t, reference.UserID, owner)
		require.Equal(t, uuid.Nil, after)

		started = append(started, info.WorkflowType.Name)
	})
	start := env.Now()
	env.ExecuteWorkflow(workflows.DeleteSegment, reference)
	require.NoError(t, env.GetWorkflowError())
	require.Less(t, env.Now().Sub(start), time.Hour)
	require.Equal(t,
		[]string{workflows.RefreshMatchingSummariesWorkflow, workflows.RefreshActivityAchievementsWorkflow}, started)
}

func TestFailedSegmentDeletionDoesNotStartPublication(t *testing.T) {
	t.Parallel()

	env := mutationEnvironment(t)
	env.OnActivity(workflows.ApplySegmentDeletion, mock.Anything, mock.Anything).
		Return(temporal.NewNonRetryableApplicationError("missing", workflows.SegmentNotFoundError, nil)).Once()
	expectChildStarts(t, env, workflows.RefreshActivityAchievementsWorkflow, 0)
	env.ExecuteWorkflow(workflows.DeleteSegment, segment.Reference{})
	require.Error(t, env.GetWorkflowError())
}

func delayedAchievementRefresh(ctx workflow.Context, _, _ uuid.UUID) error {
	return workflow.Sleep(ctx, time.Hour)
}
