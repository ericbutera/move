package application

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/uploads"
	uploadworkflow "github.com/ericbutera/move/workers/activities/workflows/uploads"
	"github.com/google/uuid"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

type TemporalSubmitter struct{ connection client.Client }

func NewTemporalSubmitter(connection client.Client) *TemporalSubmitter {
	return &TemporalSubmitter{connection: connection}
}

func (submitter *TemporalSubmitter) Start(ctx context.Context, command activities.Command) error {
	// A submission has one attempt ID; retries within that attempt keep their execution identity.
	_, err := submitter.connection.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID: command.WorkflowID(), TaskQueue: activities.TaskQueue,
		WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}, uploadworkflow.UploadActivityWorkflowName, command)

	if _, ok := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); ok {
		return uploads.ErrRunning
	}

	return err
}

func (submitter *TemporalSubmitter) Status(ctx context.Context, ownerID, id uuid.UUID) (string, error) {
	command := activities.Command{ID: id, OwnerID: ownerID}

	description, err := submitter.connection.DescribeWorkflowExecution(ctx, command.WorkflowID(), "")
	if _, missing := errors.AsType[*serviceerror.NotFound](err); missing {
		return "not_submitted", nil
	}

	if err != nil {
		return "", err
	}

	switch description.GetWorkflowExecutionInfo().GetStatus() {
	case enums.WORKFLOW_EXECUTION_STATUS_RUNNING:
		return "processing", nil
	case enums.WORKFLOW_EXECUTION_STATUS_FAILED, enums.WORKFLOW_EXECUTION_STATUS_TIMED_OUT:
		return "failed", nil
	case enums.WORKFLOW_EXECUTION_STATUS_CANCELED, enums.WORKFLOW_EXECUTION_STATUS_TERMINATED:
		return "cancelled", nil
	default:
		return "unavailable", nil
	}
}
