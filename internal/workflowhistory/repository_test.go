package workflowhistory_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/ericbutera/move/internal/workflowhistory"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/common/v1"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/api/workflow/v1"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/mocks"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func executionInfo() *workflow.WorkflowExecutionInfo {
	return &workflow.WorkflowExecutionInfo{
		Execution: &common.WorkflowExecution{WorkflowId: "strava/message", RunId: uuid.NewString()},
		Type:      &common.WorkflowType{Name: "strava.delivery"}, TaskQueue: "activity-ingestion",
		Status: enums.WORKFLOW_EXECUTION_STATUS_COMPLETED, StartTime: timestamppb.New(time.Date(2026, 11, 7, 10, 0, 0, 0, time.UTC)),
		CloseTime: timestamppb.New(time.Date(2026, 11, 7, 10, 2, 0, 0, time.UTC)),
	}
}

func TestListUsesNativeBoundedPagingWithoutDescribingEveryRun(t *testing.T) {
	t.Parallel()

	connection := &mocks.Client{}

	connection.Test(t)
	defer connection.AssertExpectations(t)

	info := executionInfo()
	connection.On("ListWorkflow", mock.Anything, mock.MatchedBy(func(request *workflowservice.ListWorkflowExecutionsRequest) bool {
		return request.GetNamespace() == "move" && request.GetPageSize() == 20 && len(request.GetNextPageToken()) == 0
	})).Return(&workflowservice.ListWorkflowExecutionsResponse{Executions: []*workflow.WorkflowExecutionInfo{info}, NextPageToken: []byte("next")}, nil).Once()
	repository := workflowhistory.New(connection, workflowhistory.Settings{Namespace: "move", UIURL: "https://temporal.example.test"})
	result, err := repository.List(t.Context(), models.WorkflowListRequest{Page: 1, PerPage: 20})
	require.NoError(t, err)
	require.Len(t, result.Executions, 1)
	require.Equal(t, int64(120), result.Executions[0].DurationSeconds)
	require.Equal(t, "completed", result.Executions[0].Status)
	require.Contains(t, result.Executions[0].TemporalURL, "strava%2Fmessage/")
	require.NotEmpty(t, result.NextCursor)

	_, err = repository.List(t.Context(), models.WorkflowListRequest{Page: 2, PerPage: 20, Cursor: result.NextCursor, Status: "failed"})
	require.ErrorIs(t, err, pagination.ErrInvalidCursor)
}

func TestDetailsReadsExactRunAndRestrictsMoveQueues(t *testing.T) {
	t.Parallel()

	info := executionInfo()
	request := models.WorkflowRunRequest{WorkflowID: info.GetExecution().GetWorkflowId(), RunID: uuid.MustParse(info.GetExecution().GetRunId())}
	connection := &mocks.Client{}

	connection.Test(t)
	defer connection.AssertExpectations(t)

	connection.On("DescribeWorkflowExecution", mock.Anything, request.WorkflowID, request.RunID.String()).Return(
		&workflowservice.DescribeWorkflowExecutionResponse{WorkflowExecutionInfo: info}, nil).Twice()
	repository := workflowhistory.New(connection, workflowhistory.Settings{Namespace: "move"})
	details, err := repository.Details(t.Context(), request)
	require.NoError(t, err)
	require.Equal(t, request.RunID.String(), details.RunID)
	require.Empty(t, details.Progress)

	info.TaskQueue = "another-application"
	_, err = repository.Details(t.Context(), request)
	require.ErrorIs(t, err, models.ErrWorkflowNotFound)
}

func TestReadErrorsRemainVisible(t *testing.T) {
	t.Parallel()

	for _, item := range []struct{ failure, expected error }{
		{serviceerror.NewNotFound("expired"), models.ErrWorkflowNotFound},
		{serviceerror.NewUnavailable("offline"), models.ErrWorkflowUnavailable},
		{context.DeadlineExceeded, models.ErrWorkflowUnavailable},
		{context.Canceled, context.Canceled},
	} {
		connection := &mocks.Client{}
		connection.Test(t)
		connection.On("DescribeWorkflowExecution", mock.Anything, "missing", mock.Anything).Return(nil, item.failure).Once()
		_, err := workflowhistory.New(connection, workflowhistory.Settings{Namespace: "move"}).Details(t.Context(), models.WorkflowRunRequest{WorkflowID: "missing", RunID: uuid.New()})
		require.ErrorIs(t, err, item.expected)
		connection.AssertExpectations(t)
	}
}
