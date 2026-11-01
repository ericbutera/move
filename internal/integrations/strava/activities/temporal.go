package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	"github.com/google/uuid"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

type TemporalSubmitter struct {
	connection client.Client
	queue      string
}

func NewTemporalSubmitter(connection client.Client, queue string) *TemporalSubmitter {
	return &TemporalSubmitter{connection: connection, queue: queue}
}

func (submitter *TemporalSubmitter) Submit(
	ctx context.Context, workflowID string, input workflows.ImportInput,
) error {
	if input.UserID == uuid.Nil || input.DeliveryID == uuid.Nil || workflowID != input.WorkflowID() {
		return ErrCollision
	}

	_, err := submitter.connection.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID: workflowID, TaskQueue: submitter.queue,
		WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}, workflows.Name, input)
	if _, already := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); already {
		return nil
	}

	return err
}
