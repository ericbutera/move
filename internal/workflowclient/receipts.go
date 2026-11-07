package workflowclient

import (
	"context"
	"errors"
	"fmt"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/core/workflowmetadata"
	stravaflows "github.com/ericbutera/move/internal/integrations/strava/workflows"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

func (starter *Activities) ReceiptExecution(ctx context.Context, id string) (models.AdminReceiptExecution, error) {
	result := models.AdminReceiptExecution{Status: "not_found"}

	description, err := starter.connection.DescribeWorkflowExecution(ctx, id, "")
	if _, missing := errors.AsType[*serviceerror.NotFound](err); missing {
		return result, nil
	}

	if err != nil {
		return result, fmt.Errorf("%w: %w", models.ErrAdminReceiptUnavailable, err)
	}

	info := description.GetWorkflowExecutionInfo()
	if info.GetType().GetName() != stravaflows.Name {
		return result, models.ErrAdminReceiptState
	}

	result.RunID, err = uuid.Parse(info.GetExecution().GetRunId())
	if err != nil {
		return result, models.ErrAdminReceiptUnavailable
	}

	result.Status = receiptStatus(info.GetStatus())
	result.CanRerun = info.GetStatus() == enums.WORKFLOW_EXECUTION_STATUS_FAILED ||
		info.GetStatus() == enums.WORKFLOW_EXECUTION_STATUS_TIMED_OUT

	return result, nil
}

func receiptStatus(status enums.WorkflowExecutionStatus) string {
	switch status {
	case enums.WORKFLOW_EXECUTION_STATUS_RUNNING:
		return "running"
	case enums.WORKFLOW_EXECUTION_STATUS_COMPLETED:
		return "completed"
	case enums.WORKFLOW_EXECUTION_STATUS_FAILED:
		return "failed"
	case enums.WORKFLOW_EXECUTION_STATUS_TIMED_OUT:
		return "timed_out"
	case enums.WORKFLOW_EXECUTION_STATUS_CANCELED:
		return "cancelled"
	case enums.WORKFLOW_EXECUTION_STATUS_TERMINATED:
		return "terminated"
	default:
		return "unknown"
	}
}

// RerunReceipt starts only failed executions with the original delivery input and stable identity.
func (starter *Activities) RerunReceipt(ctx context.Context, receipt models.AdminReceipt, runID uuid.UUID) error {
	input := stravaflows.ImportInput{UserID: receipt.UserID, MessageID: receipt.DeliveryID}
	if input.UserID == uuid.Nil || input.MessageID == uuid.Nil || receipt.WorkflowID != input.WorkflowID() || runID == uuid.Nil {
		return models.ErrAdminReceiptState
	}

	current, err := starter.ReceiptExecution(ctx, receipt.WorkflowID)
	if err != nil {
		return err
	}

	if !current.CanRerun || current.RunID != runID {
		return models.ErrAdminReceiptState
	}

	options := client.StartWorkflowOptions{
		ID: receipt.WorkflowID, TaskQueue: workflows.TaskQueue,
		WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
		WorkflowIDConflictPolicy:                 enums.WORKFLOW_ID_CONFLICT_POLICY_FAIL,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}
	workflowmetadata.Apply(&options, starter.indexed, workflowmetadata.Owner{UserID: input.UserID, Provider: "strava"})

	_, err = starter.connection.ExecuteWorkflow(ctx, options, stravaflows.Name, input)
	if _, started := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); started {
		return models.ErrAdminReceiptState
	}

	if err != nil {
		return fmt.Errorf("%w: %w", models.ErrAdminReceiptUnavailable, err)
	}

	return nil
}
