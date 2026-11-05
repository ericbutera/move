package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestReprocessingCompletesReplacementOutputsBeforeGuardedPublication(t *testing.T) {
	t.Parallel()

	env := environment()

	replacement := activity.Replacement{
		Source:      activity.Import{RawActivity: "file:///ride.fit"},
		RecordingID: uuid.New(),
	}
	expectReplacementOutputs(env, replacement, activity.Reference{RecordingID: replacement.RecordingID})
	env.ExecuteWorkflow(workflows.ReprocessActivity, replacement)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}
