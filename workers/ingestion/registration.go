package ingestion

import (
	"github.com/ericbutera/move/internal/integrations/garmin"
	"github.com/ericbutera/move/internal/integrations/strava"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// register only registers the entry workflows, shared ActivityImport DAG and Temporal Activities.
// It must not enqueue workflows or perform any other work.
func register(runner worker.Worker) {
	runner.RegisterWorkflowWithOptions(
		workflows.ActivityImport, workflow.RegisterOptions{Name: workflows.ImportWorkflow},
	)
	runner.RegisterWorkflowWithOptions(
		workflows.ManualUpload, workflow.RegisterOptions{Name: workflows.ManualUploadWorkflow},
	)
	runner.RegisterWorkflowWithOptions(
		workflows.BulkUpload, workflow.RegisterOptions{Name: workflows.BulkUploadWorkflow},
	)
	runner.RegisterActivityWithOptions(
		LoadFIT, sdkactivity.RegisterOptions{Name: workflows.LoadFITActivity},
	)
	runner.RegisterActivityWithOptions(
		LoadGPX, sdkactivity.RegisterOptions{Name: workflows.LoadGPXActivity},
	)
	runner.RegisterActivityWithOptions(
		LoadTCX, sdkactivity.RegisterOptions{Name: workflows.LoadTCXActivity},
	)
	runner.RegisterActivityWithOptions(
		SaveActivity, sdkactivity.RegisterOptions{Name: workflows.SaveActivity},
	)
	garmin.Register(runner)
	strava.Register(runner)
}
