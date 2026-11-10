package workflows_test

import (
	"errors"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"
	"go.temporal.io/sdk/workflow"
)

func segmentRegeneration(count int) segment.Regeneration {
	owner := uuid.New()

	state := segment.Regeneration{UserID: owner, RequestedBy: uuid.New()}
	for range count {
		state.Segments = append(state.Segments, segment.Reference{
			ID: uuid.New(), UserID: owner, CreatedAt: time.Date(2026, time.November, 9, 12, 0, 0, 0, time.UTC), SHA256: "source", Rematch: true,
		})
	}

	return state
}

func TestSegmentRegenerationRunsOneSegmentAtATimeAndPublishesProgress(t *testing.T) {
	t.Parallel()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	state := segmentRegeneration(2)
	events := []string{}
	rebuild := func(ctx workflow.Context, history segment.RegenerationHistory) error {
		reference := history.Definition
		events = append(events, "start:"+reference.ID.String())

		if err := workflow.Sleep(ctx, time.Second); err != nil {
			return err
		}

		events = append(events, "end:"+reference.ID.String())

		return nil
	}
	env.RegisterWorkflowWithOptions(rebuild, workflow.RegisterOptions{Name: workflows.SegmentRegenerationHistoryWorkflow})
	env.RegisterDelayedCallback(func() {
		progress, err := env.QueryWorkflow(workflows.SegmentRegenerationProgressQuery)
		require.NoError(t, err)

		var current segment.Regeneration
		require.NoError(t, progress.Get(&current))
		require.Zero(t, current.Processed)
		require.Equal(t, "processing", current.Phase)
	}, 500*time.Millisecond)
	env.RegisterWorkflowWithOptions(func(_ workflow.Context, input segment.RegenerationHighlights) error {
		require.Len(t, input.Segments, len(state.Segments))

		return nil
	}, workflow.RegisterOptions{Name: workflows.SegmentRegenerationHighlightsWorkflow})
	env.ExecuteWorkflow(workflows.RegenerateSegments, state)
	require.NoError(t, env.GetWorkflowError())

	var result segment.Regeneration
	require.NoError(t, env.GetWorkflowResult(&result))
	require.Equal(t, 2, result.Processed)
	require.Zero(t, result.Failed)
	require.Equal(t, "finished", result.Phase)
	require.Equal(t, []string{
		"start:" + state.Segments[0].ID.String(), "end:" + state.Segments[0].ID.String(),
		"start:" + state.Segments[1].ID.String(), "end:" + state.Segments[1].ID.String(),
	}, events)
}

func TestSegmentRegenerationContinuesAfterFailuresAndBoundsErrorDetails(t *testing.T) {
	t.Parallel()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	state := segmentRegeneration(22)
	rebuild := func(_ workflow.Context, history segment.RegenerationHistory) error {
		reference := history.Definition
		if reference.ID == state.Segments[21].ID {
			return nil
		}

		return temporal.NewNonRetryableApplicationError("bad route", "BadRoute", nil)
	}
	env.RegisterWorkflowWithOptions(rebuild, workflow.RegisterOptions{Name: workflows.SegmentRegenerationHistoryWorkflow})
	env.RegisterWorkflowWithOptions(func(_ workflow.Context, input segment.RegenerationHighlights) error {
		require.Len(t, input.Segments, len(state.Segments))

		return nil
	}, workflow.RegisterOptions{Name: workflows.SegmentRegenerationHighlightsWorkflow})
	env.ExecuteWorkflow(workflows.RegenerateSegments, state)
	failure, ok := errors.AsType[*temporal.ApplicationError](env.GetWorkflowError())
	require.True(t, ok)
	require.Equal(t, workflows.SegmentRegenerationFailed, failure.Type())

	var result segment.Regeneration
	require.NoError(t, failure.Details(&result))
	require.Equal(t, 1, result.Processed)
	require.Equal(t, 21, result.Failed)
	require.Len(t, result.Errors, 20)
	require.Equal(t, "finished", result.Phase)
	require.Equal(t, state.Segments[0].ID, result.Errors[0].SegmentID)
}

func TestSegmentRegenerationCancellationStopsBeforeTheNextSegment(t *testing.T) {
	t.Parallel()

	var suite testsuite.WorkflowTestSuite

	env := suite.NewTestWorkflowEnvironment()
	started := 0
	rebuild := func(ctx workflow.Context, _ segment.RegenerationHistory) error {
		started++

		return workflow.Sleep(ctx, time.Hour)
	}
	env.RegisterWorkflowWithOptions(rebuild, workflow.RegisterOptions{Name: workflows.SegmentRegenerationHistoryWorkflow})
	env.RegisterDelayedCallback(env.CancelWorkflow, time.Second)
	env.ExecuteWorkflow(workflows.RegenerateSegments, segmentRegeneration(2))
	require.True(t, temporal.IsCanceledError(env.GetWorkflowError()))
	require.Equal(t, 1, started)
}
