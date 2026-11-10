package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func segmentRebuildReference() segment.Reference {
	return segmentRegeneration(1).Segments[0]
}

func TestSegmentUploadAndExplicitRebuildUseTheSharedHistoryEngine(t *testing.T) {
	t.Parallel()

	for _, rematch := range []bool{false, true} {
		env := segmentEnvironment()
		reference := segmentRebuildReference()
		reference.Rematch = rematch
		events := []string{}

		env.RegisterWorkflowWithOptions(func(_ workflow.Context, state segment.RegenerationHistory) error {
			expected := reference
			expected.Rematch = true
			require.Equal(t, expected, state.Definition)

			events = append(events, "history")

			return nil
		}, workflow.RegisterOptions{Name: workflows.SegmentRegenerationHistoryWorkflow})
		env.RegisterWorkflowWithOptions(func(_ workflow.Context, state segment.RegenerationHighlights) error {
			require.Equal(t, reference.ID, state.Segments[0])

			events = append(events, "highlights")

			return nil
		}, workflow.RegisterOptions{Name: workflows.SegmentRegenerationHighlightsWorkflow})
		env.ExecuteWorkflow(workflows.SegmentRebuild, reference)
		require.NoError(t, env.GetWorkflowError())
		require.Equal(t, []string{"history", "highlights"}, events)
	}
}

func TestSegmentRebuildCancellationStopsHighlights(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	env.RegisterWorkflowWithOptions(func(_ workflow.Context, _ segment.RegenerationHistory) error {
		return temporal.NewCanceledError()
	}, workflow.RegisterOptions{Name: workflows.SegmentRegenerationHistoryWorkflow})
	env.ExecuteWorkflow(workflows.SegmentRebuild, segmentRebuildReference())
	require.True(t, temporal.IsCanceledError(env.GetWorkflowError()))
}

func TestQueuedRouteReplacementFailsWithoutStartingMatching(t *testing.T) {
	t.Parallel()

	env := segmentEnvironment()
	reference := segmentRebuildReference()
	reference.Replacement = &segment.Replacement{Original: activity.ObjectReference{SHA256: "new-source"}}
	env.OnActivity(workflows.ApplySegmentReplacement, mock.Anything, reference).Return(temporal.NewNonRetryableApplicationError("immutable", "ImmutableSegment", nil)).Once()
	env.OnActivity(workflows.SetSegmentProcessing, mock.Anything, reference, segment.ProcessingFailed).Return(true, nil).Once()
	env.ExecuteWorkflow(workflows.SegmentRebuild, reference)
	require.ErrorContains(t, env.GetWorkflowError(), "immutable")
	env.AssertExpectations(t)
}
