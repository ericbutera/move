package workflows_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/testsuite"
)

func expectPreview(env *testsuite.TestWorkflowEnvironment, reference activity.Reference) {
	expectPreviewStage(env, reference, workflows.CreatePreviewImage)
}

func expectPreviewStage(env *testsuite.TestWorkflowEnvironment, reference activity.Reference, name string) {
	env.OnActivity(name, mock.MatchedBy(func(ctx context.Context) bool {
		return sdkactivity.GetInfo(ctx).TaskQueue == workflows.PreviewTaskQueue
	}), reference).Return(nil).Once()
}

func TestPresentationRoutesOnlyThePreviewToItsWorker(t *testing.T) {
	t.Parallel()

	env, source, reference := presentationEnvironment()
	expectPresentation(env, source, reference, "")
	env.SetOnActivityStartedListener(func(info *sdkactivity.Info, _ context.Context, _ converter.EncodedValues) {
		if info.ActivityType.Name != workflows.CreatePreviewImage {
			require.NotEqual(t, workflows.PreviewTaskQueue, info.TaskQueue)
		}
	})
	env.ExecuteWorkflow(workflows.EnrichActivity, source, reference)
	require.NoError(t, env.GetWorkflowError())
	env.AssertExpectations(t)
}
