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

func expectReplacementOutputs(env *testsuite.TestWorkflowEnvironment, replacement activity.Replacement,
	reference activity.Reference,
) {
	id := reference.RecordingID.String()
	env.OnActivity(workflows.CreateReplacementSamples, mock.Anything, replacement).Return(id, nil).Once()

	for _, name := range []string{
		workflows.CreateActivityDetail, workflows.CreateActivitySummary, workflows.CreateActivityRoute,
	} {
		env.OnActivity(name, mock.Anything, replacement.Source, id).Return(nil).Once()
	}

	env.OnActivity(workflows.SaveReplacementActivity, mock.Anything, replacement, id).Return(reference, nil).Once()
}

func TestLateMetadataReusesOutputStagesBeforeOneAnalysisWithoutChildFinalization(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{
		RawActivity: "file:///ride.tcx",
		Metadata:    &activity.ObjectReference{URI: "file:///metadata.json"},
	}
	first := activity.Reference{RecordingID: uuid.New()}
	next := activity.Reference{RecordingID: uuid.New()}
	replacement := activity.Replacement{Source: source, Expected: first, RecordingID: next.RecordingID}
	expectOutputs(env, source, first.RecordingID.String())
	env.OnActivity(workflows.SaveActivity, mock.Anything, source, first.RecordingID.String()).Return(first, nil).Once()
	env.OnActivity(workflows.PrepareMetadata, mock.Anything, source, first).Return(replacement, nil).Once()
	expectReplacementOutputs(env, replacement, next)
	expectActivityFacts(env, next)
	env.ExecuteWorkflow(workflows.ActivityImport, source)
	require.NoError(t, env.GetWorkflowError())

	var saved string
	require.NoError(t, env.GetWorkflowResult(&saved))
	require.Equal(t, next.RecordingID.String(), saved)
	env.AssertExpectations(t)
}

func TestAlreadyLinkedMetadataDoesNotRebuildTheRecording(t *testing.T) {
	t.Parallel()

	env := environment()
	source := activity.Import{
		RawActivity: "file:///ride.tcx",
		Metadata:    &activity.ObjectReference{URI: "file:///metadata.json"},
	}
	selected := activity.Reference{RecordingID: uuid.New()}
	expectOutputs(env, source, selected.RecordingID.String())
	env.OnActivity(workflows.SaveActivity, mock.Anything, source, selected.RecordingID.String()).
		Return(selected, nil).Once()
	env.OnActivity(workflows.PrepareMetadata, mock.Anything, source, selected).
		Return(activity.Replacement{}, nil).Once()
	expectActivityFacts(env, selected)
	env.ExecuteWorkflow(workflows.ActivityImport, source)
	require.NoError(t, env.GetWorkflowError())
	env.AssertNotCalled(t, workflows.CreateReplacementSamples, mock.Anything, mock.Anything)
	env.AssertExpectations(t)
}
