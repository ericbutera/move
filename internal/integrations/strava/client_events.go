package strava

import (
	"context"
	"fmt"

	"go.temporal.io/sdk/client"
)

func (starter *WorkflowClient) StartChange(ctx context.Context, input ChangeInput) (client.WorkflowRun, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	options := starter.startOptions(input.Scope, ChangeWorkflowName)
	options.ID += fmt.Sprintf("/activity/%d/%s", input.ActivityID, input.Operation)

	return starter.temporal.ExecuteWorkflow(ctx, options, ChangeWorkflowName, input)
}

func (starter *WorkflowClient) StartWebhook(ctx context.Context, input WebhookInput) (client.WorkflowRun, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	options := starter.startOptions(input.Scope, WebhookWorkflowName)
	options.ID += fmt.Sprintf("/%s/%d/%s/%d/%d",
		input.ObjectType, input.ObjectID, input.Aspect, input.SubscriptionID, input.EventTime)

	return starter.temporal.ExecuteWorkflow(ctx, options, WebhookWorkflowName, input)
}
