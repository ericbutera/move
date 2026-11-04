package workflows_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
)

func TestReprocessingCompletesReplacementOutputsBeforeGuardedPublication(t *testing.T) {
	t.Parallel()

	env := environment()
	steps := &ingestion.Activities{}
	env.RegisterActivityWithOptions(steps.CreateReplacementSamples,
		sdkactivity.RegisterOptions{Name: workflows.CreateReplacementSamples})
	env.RegisterActivityWithOptions(steps.SaveReplacementActivity,
		sdkactivity.RegisterOptions{Name: workflows.SaveReplacementActivity})

	replacement := activity.Replacement{
		Source:      activity.Import{RawActivity: "file:///ride.fit"},
		RecordingID: uuid.New(),
	}
	id := replacement.RecordingID.String()
	reference := activity.Reference{RecordingID: replacement.RecordingID}
	env.OnActivity(workflows.CreateReplacementSamples, mock.Anything, replacement).Return(id, nil).Once()

	for _, name := range []string{
		workflows.CreateActivityDetail,
		workflows.CreateActivitySummary, workflows.CreateActivityRoute,
	} {
		env.OnActivity(name, mock.Anything, replacement.Source, id).Return(nil).Once()
	}

	env.OnActivity(workflows.SaveReplacementActivity, mock.Anything, replacement, id).Return(reference, nil).Once()
	env.ExecuteWorkflow(workflows.ReprocessActivity, replacement)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}
