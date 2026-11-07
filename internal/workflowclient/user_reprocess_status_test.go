package workflowclient_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/workflowclient"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	common "go.temporal.io/api/common/v1"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	execution "go.temporal.io/api/workflow/v1"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/mocks"
	"go.temporal.io/sdk/temporal"
)

func reprocessDescription(status enums.WorkflowExecutionStatus) *workflowservice.DescribeWorkflowExecutionResponse {
	return &workflowservice.DescribeWorkflowExecutionResponse{WorkflowExecutionInfo: &execution.WorkflowExecutionInfo{
		Execution: &common.WorkflowExecution{RunId: "current-run"}, Status: status,
	}}
}

func TestRunningAccountReprocessingReadsCurrentRunProgress(t *testing.T) {
	t.Parallel()

	engine := &mocks.Client{}
	owner := uuid.New()
	id := "activities-reprocess:" + owner.String()
	engine.On("DescribeWorkflowExecution", mock.Anything, id, "").Return(reprocessDescription(enums.WORKFLOW_EXECUTION_STATUS_RUNNING), nil).Once()

	progress := &mocks.Value{}
	progress.On("Get", mock.Anything).Run(func(args mock.Arguments) {
		value, ok := args.Get(0).(*activity.UserReprocessSummary)
		require.True(t, ok)

		value.Scope.UserID = owner
		value.Result.Processed = 26
	}).Return(nil).Once()
	engine.On("QueryWorkflow", mock.Anything, id, "current-run", workflows.UserReprocessProgressQuery).Return(progress, nil).Once()
	result, err := workflowclient.New(engine).UserReprocessStatus(t.Context(), owner)
	require.NoError(t, err)
	require.Equal(t, "running", result.Status)
	require.Equal(t, 26, result.Summary.Result.Processed)
	engine.AssertExpectations(t)
	progress.AssertExpectations(t)
}

func TestAccountReprocessStatusDoesNotInventMissingHistory(t *testing.T) {
	t.Parallel()

	engine := &mocks.Client{}
	owner := uuid.New()
	engine.On("DescribeWorkflowExecution", mock.Anything, "activities-reprocess:"+owner.String(), "").Return(nil, serviceerror.NewNotFound("expired")).Once()
	result, err := workflowclient.New(engine).UserReprocessStatus(t.Context(), owner)
	require.NoError(t, err)
	require.Equal(t, "not_found", result.Status)
	require.Nil(t, result.Summary)
	engine.AssertExpectations(t)
}

func TestClosedAccountReprocessingRetainsPartialCounts(t *testing.T) {
	t.Parallel()

	engine := &mocks.Client{}
	owner := uuid.New()
	id := "activities-reprocess:" + owner.String()
	engine.On("DescribeWorkflowExecution", mock.Anything, id, "").Return(reprocessDescription(enums.WORKFLOW_EXECUTION_STATUS_FAILED), nil).Once()

	run := &mocks.WorkflowRun{}
	completed := activity.UserReprocessSummary{Scope: activity.UserReprocessScope{UserID: owner, Total: 27}, Result: activity.UserReprocessResult{Processed: 26, Failed: 1, Phase: "finished"}}
	run.On("Get", mock.Anything, mock.Anything).Return(temporal.NewNonRetryableApplicationError("One failed", "UserReprocessFailed", nil, completed)).Once()
	engine.On("GetWorkflow", mock.Anything, id, "current-run").Return(run).Once()
	result, err := workflowclient.New(engine).UserReprocessStatus(t.Context(), owner)
	require.NoError(t, err)
	require.Equal(t, "partial", result.Status)
	require.Equal(t, 26, result.Summary.Result.Processed)
	require.Equal(t, 1, result.Summary.Result.Failed)
	engine.AssertExpectations(t)
	run.AssertExpectations(t)
}
