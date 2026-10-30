package strava

import (
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// Register wires deferred gateway workflows; the import worker registers shared publication separately.
func Register(registry worker.Registry) {
	registry.RegisterWorkflowWithOptions(SyncWorkflow, workflow.RegisterOptions{Name: SyncWorkflowName})
	registry.RegisterWorkflowWithOptions(CaptureWorkflow, workflow.RegisterOptions{Name: CaptureWorkflowName})
	registry.RegisterWorkflowWithOptions(ChangeWorkflow, workflow.RegisterOptions{Name: ChangeWorkflowName})
	registry.RegisterWorkflowWithOptions(WebhookWorkflow, workflow.RegisterOptions{Name: WebhookWorkflowName})
	registry.RegisterWorkflowWithOptions(DisconnectWorkflow, workflow.RegisterOptions{Name: DisconnectWorkflowName})
}
