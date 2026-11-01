package worker

import (
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func register(registry worker.Registry, steps *Processor) {
	registry.RegisterWorkflowWithOptions(workflows.ImportActivity,
		workflow.RegisterOptions{Name: workflows.Name})
	registry.RegisterActivityWithOptions(steps.PrepareActivityFile,
		activity.RegisterOptions{Name: workflows.PrepareActivityFile})
}
