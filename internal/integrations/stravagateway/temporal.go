package stravagateway

import (
	"context"
	"errors"

	integration "github.com/ericbutera/move/internal/integrations/strava"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/client"
)

type TemporalSubmitter struct {
	starter *integration.WorkflowClient
}

func NewTemporalSubmitter(connection client.Client, queue string) *TemporalSubmitter {
	return &TemporalSubmitter{starter: integration.NewWorkflowClient(connection, queue)}
}

func (submitter *TemporalSubmitter) Submit(
	ctx context.Context, workflowID string, input integration.WebhookInput,
) error {
	if workflowID != integration.WebhookWorkflowID(input) {
		return ErrCollision
	}

	_, err := submitter.starter.StartDelivery(ctx, input)

	if _, ok := errors.AsType[*serviceerror.WorkflowExecutionAlreadyStarted](err); ok {
		return nil
	}

	return err
}
