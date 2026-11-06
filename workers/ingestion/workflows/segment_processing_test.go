package workflows_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func segmentRebuildReference() segment.Reference {
	return segment.Reference{
		ID: uuid.New(), UserID: uuid.New(), CreatedAt: time.Date(2026, time.November, 5, 12, 0, 0, 0, time.UTC),
	}
}

func expectSegmentProcessing(env *testsuite.TestWorkflowEnvironment, reference segment.Reference,
	outcome segment.ProcessingStatus,
) {
	env.OnActivity(workflows.SetSegmentProcessing, mock.Anything, reference, segment.ProcessingPending).
		Return(true, nil).Once()
	env.OnActivity(workflows.SetSegmentProcessing, mock.Anything, reference, outcome).Return(true, nil).Once()
}

func TestSegmentRebuildSkipsDeletedOrRecreatedDefinition(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	reference := segmentRebuildReference()
	env.OnActivity(workflows.SetSegmentProcessing, mock.Anything, reference, segment.ProcessingPending).
		Return(false, nil).Once()
	env.ExecuteWorkflow(workflows.SegmentRebuild, reference)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}

func TestSegmentRebuildCancellationSavesOutcomeWithoutPublishing(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	reference := segmentRebuildReference()
	expectSegmentProcessing(env, reference, segment.ProcessingCancelled)
	env.RegisterWorkflowWithOptions(workflows.SegmentRebuildPages,
		workflow.RegisterOptions{Name: workflows.SegmentRebuildPagesWorkflow})
	env.OnWorkflow(workflows.SegmentRebuildPagesWorkflow, mock.Anything, reference.UserID, reference.ID, uuid.Nil, false).
		Return(temporal.NewCanceledError()).Once()
	env.ExecuteWorkflow(workflows.SegmentRebuild, reference)
	require.True(t, temporal.IsCanceledError(env.GetWorkflowError()))
	env.AssertExpectations(t)
}

func TestSegmentRebuildCancelledBeforeMatchingStillSavesOutcome(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	reference := segmentRebuildReference()
	env.OnActivity(workflows.SetSegmentProcessing, mock.Anything, reference, segment.ProcessingPending).
		Return(true, nil).After(time.Hour).Once()
	env.OnActivity(workflows.SetSegmentProcessing, mock.Anything, reference, segment.ProcessingCancelled).
		Return(true, nil).Once()
	env.RegisterDelayedCallback(env.CancelWorkflow, time.Second)
	env.ExecuteWorkflow(workflows.SegmentRebuild, reference)
	require.True(t, temporal.IsCanceledError(env.GetWorkflowError()))
	env.AssertExpectations(t)
}

func TestReplacementUsesNewSourceBeforeStartingMatching(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	reference := segmentRebuildReference()
	reference.Replacement = &segment.Replacement{Original: activity.ObjectReference{SHA256: "new-source"}}
	env.OnActivity(workflows.ApplySegmentReplacement, mock.Anything, reference).Return(nil).Once()
	selected := reference
	selected.Replacement = nil
	selected.SHA256 = "new-source"
	expectSegmentProcessing(env, selected, segment.ProcessingCancelled)
	env.RegisterWorkflowWithOptions(workflows.SegmentRebuildPages, workflow.RegisterOptions{Name: workflows.SegmentRebuildPagesWorkflow})
	env.OnWorkflow(workflows.SegmentRebuildPagesWorkflow, mock.Anything, reference.UserID, reference.ID, uuid.Nil, false).Return(temporal.NewCanceledError()).Once()
	env.ExecuteWorkflow(workflows.SegmentRebuild, reference)
	require.True(t, temporal.IsCanceledError(env.GetWorkflowError()))
	env.AssertExpectations(t)
}
