package processing

import (
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

func Register(runner worker.Registry, steps *Activities) {
	for name, implementation := range map[string]any{
		workflows.Name:              workflows.DeliveryImport,
		workflows.BackfillName:      workflows.Backfill,
		workflows.BackfillPagesName: workflows.BackfillPages,
		workflows.CaptureWorkflow:   workflows.CaptureImport,
	} {
		runner.RegisterWorkflowWithOptions(implementation, workflow.RegisterOptions{Name: name})
	}

	for name, implementation := range map[string]any{
		workflows.PrepareDelivery: steps.Prepare, workflows.ApplyMarker: steps.Marker,
		workflows.ListRecent: steps.List, workflows.RequestCapture: steps.Request, workflows.RetainCapture: steps.Retain,
	} {
		runner.RegisterActivityWithOptions(implementation, activity.RegisterOptions{Name: name})
	}
}
