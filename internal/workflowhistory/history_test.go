package workflowhistory_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/workflowhistory"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.temporal.io/api/common/v1"
	"go.temporal.io/api/enums/v1"
	"go.temporal.io/api/history/v1"
	"go.temporal.io/api/workflowservice/v1"
	"go.temporal.io/sdk/mocks"
	"google.golang.org/grpc"
)

type historyService struct {
	workflowservice.WorkflowServiceClient

	request *workflowservice.GetWorkflowExecutionHistoryRequest
}

func (service *historyService) GetWorkflowExecutionHistory(_ context.Context, request *workflowservice.GetWorkflowExecutionHistoryRequest,
	_ ...grpc.CallOption,
) (*workflowservice.GetWorkflowExecutionHistoryResponse, error) {
	service.request = request

	return &workflowservice.GetWorkflowExecutionHistoryResponse{History: &history.History{Events: []*history.HistoryEvent{
		{
			EventId: 17, EventType: enums.EVENT_TYPE_CHILD_WORKFLOW_EXECUTION_STARTED,
			Attributes: &history.HistoryEvent_ChildWorkflowExecutionStartedEventAttributes{ChildWorkflowExecutionStartedEventAttributes: &history.ChildWorkflowExecutionStartedEventAttributes{WorkflowExecution: &common.WorkflowExecution{WorkflowId: "child", RunId: uuid.NewString()}}},
		},
	}}}, nil
}

func TestHistoryPagesNativeEventsAndLinksExactChildRuns(t *testing.T) {
	t.Parallel()

	info := executionInfo()
	request := models.WorkflowHistoryRequest{WorkflowID: info.GetExecution().GetWorkflowId(), RunID: uuid.MustParse(info.GetExecution().GetRunId()), Page: 1, PerPage: 20}
	connection := &mocks.Client{}

	connection.Test(t)
	defer connection.AssertExpectations(t)

	service := &historyService{}

	connection.On("DescribeWorkflowExecution", mock.Anything, request.WorkflowID, request.RunID.String()).Return(
		&workflowservice.DescribeWorkflowExecutionResponse{WorkflowExecutionInfo: info}, nil).Once()
	connection.On("WorkflowService").Return(service).Once()
	result, err := workflowhistory.New(connection, workflowhistory.Settings{Namespace: "move"}).History(t.Context(), request)
	require.NoError(t, err)
	require.Equal(t, "move", service.request.GetNamespace())
	require.Equal(t, request.RunID.String(), service.request.GetExecution().GetRunId())
	require.Equal(t, int32(20), service.request.GetMaximumPageSize())
	require.Equal(t, "child", result.Events[0].Child.WorkflowID)
	require.NotEmpty(t, result.Events[0].Child.RunID)
}
