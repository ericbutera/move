package uploads_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	common "go.temporal.io/api/common/v1"
	enums "go.temporal.io/api/enums/v1"
	execution "go.temporal.io/api/workflow/v1"
	"go.temporal.io/sdk/mocks"
)

func TestRunningArchiveReadsTheActiveContinuationProgress(t *testing.T) {
	t.Parallel()
	fixture := retainedArchive(t)
	description := fixture.describe(enums.WORKFLOW_EXECUTION_STATUS_RUNNING)
	description.PendingChildren = []*execution.PendingChildExecutionInfo{{WorkflowId: "entries", RunId: "first-run", WorkflowTypeName: workflows.BulkUploadWorkflow + ".garmin"}}
	progress := &mocks.Value{}
	progress.On("Get", mock.Anything).Run(func(args mock.Arguments) {
		result, ok := args.Get(0).(*activity.ArchiveResult)
		require.True(t, ok)

		*result = activity.ArchiveResult{Total: 100, Processed: 74, Failed: 1, Skipped: 10}
	}).Return(nil).Once()
	fixture.engine.On("QueryWorkflow", mock.Anything, "entries", "", workflows.ArchiveProgressQuery).Return(progress, nil).Once()
	result := fixture.status(t)
	require.Equal(t, "Importing activities…", result.Message)
	require.Equal(t, 74, result.Summary.Processed)
	require.Equal(t, 100, result.Summary.Total)
	progress.AssertExpectations(t)
}

func TestRunningArchiveReportsPreparationAndCleanupWithoutInventingCounts(t *testing.T) {
	t.Parallel()

	for _, item := range []struct{ name, message string }{
		{workflows.PrepareArchive, "Preparing your archive…"},
		{workflows.CleanupArchive, "Removing temporary import files…"},
	} {
		t.Run(item.name, func(t *testing.T) {
			t.Parallel()
			fixture := retainedArchive(t)
			description := fixture.describe(enums.WORKFLOW_EXECUTION_STATUS_RUNNING)
			description.PendingActivities = []*execution.PendingActivityInfo{{ActivityType: &common.ActivityType{Name: item.name}}}
			result := fixture.status(t)
			require.Equal(t, item.message, result.Message)
			require.Nil(t, result.Summary)
		})
	}
}

func TestRunningArchiveReportsAggregatePublication(t *testing.T) {
	t.Parallel()
	fixture := retainedArchive(t)
	description := fixture.describe(enums.WORKFLOW_EXECUTION_STATUS_RUNNING)
	description.PendingChildren = []*execution.PendingChildExecutionInfo{{WorkflowTypeName: workflows.FinalizeImportWorkflow}}

	require.Equal(t, "Updating fitness and achievements…", fixture.status(t).Message)
}
