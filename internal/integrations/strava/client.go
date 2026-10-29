package strava

import (
	"context"
	"fmt"

	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/sdk/client"
)

type WorkflowClient struct {
	temporal client.Client
	queue    string
}

func NewWorkflowClient(temporalClient client.Client, queue string) *WorkflowClient {
	return &WorkflowClient{temporal: temporalClient, queue: queue}
}

func (starter *WorkflowClient) StartSync(ctx context.Context, input SyncInput) (client.WorkflowRun, error) {
	if err := input.Scope.Validate(); err != nil {
		return nil, err
	}

	return starter.temporal.ExecuteWorkflow(
		ctx, starter.startOptions(input.Scope, SyncWorkflowName), SyncWorkflowName, input,
	)
}

func (starter *WorkflowClient) StartCapture(ctx context.Context, input CaptureInput) (client.WorkflowRun, error) {
	if err := validateCapture(input); err != nil {
		return nil, err
	}

	options := starter.startOptions(input.Scope, CaptureWorkflowName)
	options.ID += fmt.Sprintf("/activity/%d", input.ActivityID)

	return starter.temporal.ExecuteWorkflow(ctx, options, CaptureWorkflowName, input)
}

func (starter *WorkflowClient) startOptions(scope Scope, name string) client.StartWorkflowOptions {
	return client.StartWorkflowOptions{
		ID:                       fmt.Sprintf("%s/%s/%s/%s", name, scope.OwnerID, scope.ConnectionID, scope.CommandID),
		TaskQueue:                starter.queue,
		WorkflowExecutionTimeout: runTimeout,
		WorkflowIDReusePolicy:    enums.WORKFLOW_ID_REUSE_POLICY_ALLOW_DUPLICATE_FAILED_ONLY,
		WorkflowIDConflictPolicy: enums.WORKFLOW_ID_CONFLICT_POLICY_USE_EXISTING,
	}
}
