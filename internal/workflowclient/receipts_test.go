package workflowclient_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	stravaflows "github.com/ericbutera/move/internal/integrations/strava/workflows"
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
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/mocks"
)

type receiptFixture struct {
	engine  *mocks.Client
	input   stravaflows.ImportInput
	receipt models.AdminReceipt
	runID   uuid.UUID
}

func newReceiptFixture(t *testing.T) receiptFixture {
	t.Helper()

	input := stravaflows.ImportInput{UserID: uuid.New(), MessageID: uuid.New()}
	engine := new(mocks.Client)

	t.Cleanup(func() { engine.AssertExpectations(t) })

	return receiptFixture{
		engine: engine, input: input, runID: uuid.New(),
		receipt: models.AdminReceipt{UserID: input.UserID, DeliveryID: input.MessageID, WorkflowID: input.WorkflowID()},
	}
}

func (fixture receiptFixture) expectStatus(status enums.WorkflowExecutionStatus) {
	fixture.engine.On("DescribeWorkflowExecution", mock.Anything, fixture.receipt.WorkflowID, "").Return(
		&workflowservice.DescribeWorkflowExecutionResponse{WorkflowExecutionInfo: &execution.WorkflowExecutionInfo{
			Execution: &common.WorkflowExecution{RunId: fixture.runID.String()},
			Type:      &common.WorkflowType{Name: stravaflows.Name}, Status: status,
		}}, nil).Once()
}

func TestReceiptRerunPreservesDeliveryInputAndFailedOnlyPolicy(t *testing.T) {
	t.Parallel()

	for _, status := range []enums.WorkflowExecutionStatus{enums.WORKFLOW_EXECUTION_STATUS_FAILED, enums.WORKFLOW_EXECUTION_STATUS_TIMED_OUT} {
		t.Run(status.String(), func(t *testing.T) {
			t.Parallel()

			fixture := newReceiptFixture(t)
			fixture.expectStatus(status)
			fixture.engine.On("ExecuteWorkflow", mock.Anything, client.StartWorkflowOptions{
				ID: fixture.receipt.WorkflowID, TaskQueue: workflows.TaskQueue,
				Memo:                                     map[string]any{"MoveUserId": fixture.input.UserID.String(), "MoveProvider": "strava"},
				WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
				WorkflowIDConflictPolicy:                 enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
				WorkflowExecutionErrorWhenAlreadyStarted: true,
			}, stravaflows.Name, fixture.input).Return(nil, nil).Once()
			require.NoError(t, workflowclient.New(fixture.engine).RerunReceipt(t.Context(), fixture.receipt, fixture.runID))
		})
	}
}

func TestReceiptProcessingStatusSeparatesAcceptanceFromCompletion(t *testing.T) {
	t.Parallel()

	for _, example := range []struct {
		status enums.WorkflowExecutionStatus
		name   string
		rerun  bool
	}{
		{enums.WORKFLOW_EXECUTION_STATUS_RUNNING, "running", false},
		{enums.WORKFLOW_EXECUTION_STATUS_COMPLETED, "completed", false},
		{enums.WORKFLOW_EXECUTION_STATUS_FAILED, "failed", true},
		{enums.WORKFLOW_EXECUTION_STATUS_TIMED_OUT, "timed_out", true},
		{enums.WORKFLOW_EXECUTION_STATUS_CANCELED, "cancelled", false},
		{enums.WORKFLOW_EXECUTION_STATUS_TERMINATED, "terminated", false},
		{enums.WORKFLOW_EXECUTION_STATUS_UNSPECIFIED, "unknown", false},
	} {
		t.Run(example.name, func(t *testing.T) {
			t.Parallel()

			fixture := newReceiptFixture(t)
			fixture.expectStatus(example.status)
			result, err := workflowclient.New(fixture.engine).ReceiptExecution(t.Context(), fixture.receipt.WorkflowID)
			require.NoError(t, err)
			require.Equal(t, models.AdminReceiptExecution{RunID: fixture.runID, Status: example.name, CanRerun: example.rerun}, result)
		})
	}
}

func TestReceiptRerunDoesNotRestartAChangedRun(t *testing.T) {
	t.Parallel()

	fixture := newReceiptFixture(t)
	fixture.expectStatus(enums.WORKFLOW_EXECUTION_STATUS_FAILED)
	err := workflowclient.New(fixture.engine).RerunReceipt(t.Context(), fixture.receipt, uuid.New())
	require.ErrorIs(t, err, models.ErrAdminReceiptState)
}

func TestReceiptRerunRejectsRunningCompletedAndStoppedExecutions(t *testing.T) {
	t.Parallel()

	for _, status := range []enums.WorkflowExecutionStatus{
		enums.WORKFLOW_EXECUTION_STATUS_RUNNING,
		enums.WORKFLOW_EXECUTION_STATUS_COMPLETED, enums.WORKFLOW_EXECUTION_STATUS_CANCELED, enums.WORKFLOW_EXECUTION_STATUS_TERMINATED,
	} {
		t.Run(status.String(), func(t *testing.T) {
			t.Parallel()

			fixture := newReceiptFixture(t)
			fixture.expectStatus(status)
			err := workflowclient.New(fixture.engine).RerunReceipt(t.Context(), fixture.receipt, fixture.runID)
			require.ErrorIs(t, err, models.ErrAdminReceiptState)
		})
	}
}

func TestReceiptRerunTreatsConcurrentStartsAsAConflict(t *testing.T) {
	t.Parallel()

	fixture := newReceiptFixture(t)
	fixture.expectStatus(enums.WORKFLOW_EXECUTION_STATUS_FAILED)
	fixture.engine.On("ExecuteWorkflow", mock.Anything, mock.Anything, stravaflows.Name, fixture.input).
		Return(nil, serviceerror.NewWorkflowExecutionAlreadyStarted("already rerun", "request", uuid.NewString())).Once()
	err := workflowclient.New(fixture.engine).RerunReceipt(t.Context(), fixture.receipt, fixture.runID)
	require.ErrorIs(t, err, models.ErrAdminReceiptState)
}

func TestReceiptStatusDoesNotInventExpiredHistory(t *testing.T) {
	t.Parallel()

	fixture := newReceiptFixture(t)
	fixture.engine.On("DescribeWorkflowExecution", mock.Anything, fixture.receipt.WorkflowID, "").
		Return(nil, serviceerror.NewNotFound("expired")).Once()
	result, err := workflowclient.New(fixture.engine).ReceiptExecution(t.Context(), fixture.receipt.WorkflowID)
	require.NoError(t, err)
	require.Equal(t, models.AdminReceiptExecution{Status: "not_found"}, result)
}

func TestReceiptStatusReportsTemporalOutage(t *testing.T) {
	t.Parallel()

	fixture := newReceiptFixture(t)
	fixture.engine.On("DescribeWorkflowExecution", mock.Anything, fixture.receipt.WorkflowID, "").
		Return(nil, serviceerror.NewUnavailable("unavailable")).Once()
	_, err := workflowclient.New(fixture.engine).ReceiptExecution(t.Context(), fixture.receipt.WorkflowID)
	require.ErrorIs(t, err, models.ErrAdminReceiptUnavailable)
}
