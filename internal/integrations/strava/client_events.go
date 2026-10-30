package strava

import (
	"context"
	"fmt"

	enums "go.temporal.io/api/enums/v1"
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

func (starter *WorkflowClient) StartDelivery(ctx context.Context, input WebhookInput) (client.WorkflowRun, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	options := starter.startOptions(input.Scope, WebhookWorkflowName)
	options.ID = WebhookWorkflowID(input)
	options.WorkflowIDReusePolicy = enums.WORKFLOW_ID_REUSE_POLICY_REJECT_DUPLICATE

	return starter.temporal.ExecuteWorkflow(ctx, options, WebhookWorkflowName, input)
}

func WebhookWorkflowID(input WebhookInput) string {
	return fmt.Sprintf("%s/%s/%s/%s/%s/%d/%s/%d/%d", WebhookWorkflowName,
		input.OwnerID, input.ConnectionID, input.CommandID,
		input.ObjectType, input.ObjectID, input.Aspect, input.SubscriptionID, input.EventTime)
}
