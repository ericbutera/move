package stravasync

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/core/workflowmetadata"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	"github.com/google/uuid"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

type TemporalSubmitter struct {
	connection client.Client
	queue      string
	indexed    bool
}

func NewTemporalSubmitter(connection client.Client, queue string) *TemporalSubmitter {
	return &TemporalSubmitter{connection: connection, queue: queue}
}

func (submitter *TemporalSubmitter) Submit(
	ctx context.Context, workflowID string, input workflows.ImportInput,
) error {
	if input.UserID == uuid.Nil || input.MessageID == uuid.Nil || workflowID != input.WorkflowID() {
		return ErrCollision
	}

	options := client.StartWorkflowOptions{
		ID: workflowID, TaskQueue: submitter.queue,
		WorkflowIDReusePolicy:                    enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE,
		WorkflowExecutionErrorWhenAlreadyStarted: true,
	}
	workflowmetadata.Apply(&options, submitter.indexed, workflowmetadata.Owner{UserID: input.UserID, Provider: "strava"})

	_, err := submitter.connection.ExecuteWorkflow(ctx, options, workflows.Name, input)
	if _, already := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); already {
		return nil
	}

	return err
}

func (submitter *TemporalSubmitter) WithWorkflowMetadata(indexed bool) *TemporalSubmitter {
	submitter.indexed = indexed

	return submitter
}
