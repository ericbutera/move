package workflowhistory_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/workflowhistory"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/workflow/v1"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
	"go.temporal.io/sdk/temporal"
)

func TestProgressReadsActiveProviderChildContinuation(t *testing.T) {
	t.Parallel()

	connection := &mocks.Client{}

	connection.Test(t)
	defer connection.AssertExpectations(t)

	info := executionInfo()
	info.Type.Name = workflows.BulkUploadWorkflow
	info.Status = enums.WORKFLOW_EXECUTION_STATUS_RUNNING
	progress := &mocks.Value{}

	progress.Test(t)
	defer progress.AssertExpectations(t)

	progress.On("Get", mock.Anything).Run(func(args mock.Arguments) {
		value, ok := args.Get(0).(*activity.ArchiveResult)
		require.True(t, ok)

		*value = activity.ArchiveResult{Processed: 8, Failed: 1, Skipped: 2}
	}).Return(nil).Once()
	connection.On("QueryWorkflow", mock.Anything, "provider-child", "", workflows.ArchiveProgressQuery).Return(progress, nil).Once()
	result, err := describeProgress(t, connection, &workflowservice.DescribeWorkflowExecutionResponse{
		WorkflowExecutionInfo: info,
		PendingChildren:       []*workflow.PendingChildExecutionInfo{{WorkflowId: "provider-child", RunId: "child-run", WorkflowTypeName: "upload.bulk.garmin"}},
	})
	require.NoError(t, err)
	require.Equal(t, &models.WorkflowProgress{Processed: 8, Failed: 1, Skipped: 2}, result)
}

func TestProgressReadsTypedFailureDetailsFromClosedRun(t *testing.T) {
	t.Parallel()

	connection := &mocks.Client{}

	connection.Test(t)
	defer connection.AssertExpectations(t)

	info := executionInfo()
	info.Type.Name = workflows.ReprocessUserWorkflow
	info.Status = enums.WORKFLOW_EXECUTION_STATUS_FAILED
	run := &mocks.WorkflowRun{}

	run.Test(t)
	defer run.AssertExpectations(t)

	summary := activity.UserReprocessSummary{Result: activity.UserReprocessResult{Processed: 4, Failed: 2, Phase: "finished"}}

	connection.On("GetWorkflow", mock.Anything, info.GetExecution().GetWorkflowId(), info.GetExecution().GetRunId()).Return(run).Once()
	run.On("GetWithOptions", mock.Anything, mock.Anything, client.WorkflowRunGetOptions{DisableFollowingRuns: true}).Return(temporal.NewApplicationError("partial", "UserReprocessFailed", summary)).Once()

	result, err := describeProgress(t, connection, &workflowservice.DescribeWorkflowExecutionResponse{WorkflowExecutionInfo: info})
	require.NoError(t, err)
	require.Equal(t, &models.WorkflowProgress{Processed: 4, Failed: 2, Phase: "finished"}, result)
}

func describeProgress(t *testing.T, connection *mocks.Client, description *workflowservice.DescribeWorkflowExecutionResponse) (*models.WorkflowProgress, error) {
	t.Helper()

	info := description.GetWorkflowExecutionInfo()
	request := models.WorkflowRunRequest{WorkflowID: info.GetExecution().GetWorkflowId(), RunID: uuid.MustParse(info.GetExecution().GetRunId())}
	connection.On("DescribeWorkflowExecution", mock.Anything, request.WorkflowID, request.RunID.String()).Return(description, nil).Once()
	result, err := workflowhistory.New(connection, workflowhistory.Settings{Namespace: "move"}).Details(t.Context(), request)

	return result.Progress, err
}

func TestContinuedRunsDoNotReadLaterExecutionResults(t *testing.T) {
	t.Parallel()

	connection := &mocks.Client{}

	connection.Test(t)
	defer connection.AssertExpectations(t)

	info := executionInfo()
	info.Type.Name = workflows.ReprocessUserWorkflow
	info.Status = enums.WORKFLOW_EXECUTION_STATUS_CONTINUED_AS_NEW
	result, err := describeProgress(t, connection, &workflowservice.DescribeWorkflowExecutionResponse{WorkflowExecutionInfo: info})
	require.NoError(t, err)
	require.Nil(t, result)
}

func TestSegmentRegenerationProgressReadsRunningAndPartialTasks(t *testing.T) {
	t.Parallel()

	for _, running := range []bool{true, false} {
		connection := &mocks.Client{}
		connection.Test(t)
		t.Cleanup(func() { connection.AssertExpectations(t) })

		info := executionInfo()
		info.Type.Name = workflows.SegmentRegenerationWorkflow
		summary := segment.Regeneration{Processed: 3, Failed: 1, Phase: "finished"}

		if running {
			info.Status = enums.WORKFLOW_EXECUTION_STATUS_RUNNING
			value := &mocks.Value{}
			value.Test(t)
			t.Cleanup(func() { value.AssertExpectations(t) })
			value.On("Get", mock.Anything).Run(func(args mock.Arguments) {
				result, ok := args.Get(0).(*segment.Regeneration)
				require.True(t, ok)

				*result = summary
			}).Return(nil).Once()
			connection.On("QueryWorkflow", mock.Anything, info.GetExecution().GetWorkflowId(), info.GetExecution().GetRunId(), workflows.SegmentRegenerationProgressQuery).Return(value, nil).Once()
		} else {
			info.Status = enums.WORKFLOW_EXECUTION_STATUS_FAILED
			run := &mocks.WorkflowRun{}
			run.Test(t)
			t.Cleanup(func() { run.AssertExpectations(t) })
			connection.On("GetWorkflow", mock.Anything, info.GetExecution().GetWorkflowId(), info.GetExecution().GetRunId()).Return(run).Once()
			run.On("GetWithOptions", mock.Anything, mock.Anything, client.WorkflowRunGetOptions{DisableFollowingRuns: true}).Return(temporal.NewApplicationError("partial", workflows.SegmentRegenerationFailed, summary)).Once()
		}

		progress, err := describeProgress(t, connection, &workflowservice.DescribeWorkflowExecutionResponse{WorkflowExecutionInfo: info})
		require.NoError(t, err)
		require.Equal(t, &models.WorkflowProgress{Processed: 3, Failed: 1, Phase: "finished"}, progress)
	}
}
