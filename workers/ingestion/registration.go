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
func register(runner worker.Worker, steps *Activities) {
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
		steps.LoadFIT, sdkactivity.RegisterOptions{Name: workflows.LoadFITActivity},
	)
	runner.RegisterActivityWithOptions(
		steps.LoadGPX, sdkactivity.RegisterOptions{Name: workflows.LoadGPXActivity},
	)
	runner.RegisterActivityWithOptions(
		steps.LoadTCX, sdkactivity.RegisterOptions{Name: workflows.LoadTCXActivity},
	)
	runner.RegisterActivityWithOptions(
		steps.SaveActivity, sdkactivity.RegisterOptions{Name: workflows.SaveActivity},
	)
	runner.RegisterActivityWithOptions(steps.ResolveLocation, sdkactivity.RegisterOptions{Name: workflows.ResolveLocation})
	runner.RegisterActivityWithOptions(
		steps.ReadArchiveBatch, sdkactivity.RegisterOptions{Name: workflows.ArchiveBatchActivity},
	)
	runner.RegisterActivityWithOptions(
		steps.RecordArchiveBatch, sdkactivity.RegisterOptions{Name: workflows.ArchiveReportActivity},
	)
	runner.RegisterActivityWithOptions(
		steps.FinishArchiveReport, sdkactivity.RegisterOptions{Name: workflows.ArchiveFinishActivity},
	)

	for name, implementation := range map[string]any{
		workflows.CreateActivitySamples: steps.CreateActivitySamples,
		workflows.CreateActivityDetail:  steps.CreateActivityDetail,
		workflows.CreateActivitySummary: steps.CreateActivitySummary,
		workflows.CreateActivityRoute:   steps.CreateActivityRoute,
	} {
		runner.RegisterActivityWithOptions(implementation, sdkactivity.RegisterOptions{Name: name})
	}

	garmin.Register(runner, steps.ExtractGarmin)
	strava.Register(runner, steps.ExtractStrava, steps.LoadJSON)
}
