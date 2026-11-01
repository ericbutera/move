package activities

import (
	activitymodel "github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/workers/activities/workflows"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// register connects the shared import workflow to its processing Activities.
func register(runner worker.Worker, processing *Processor) {
	runner.RegisterWorkflowWithOptions(
		workflows.ProcessActivity, workflow.RegisterOptions{Name: workflows.ProcessActivityWorkflowName},
	)
	runner.RegisterActivityWithOptions(
		processing.ParseActivityFile, activity.RegisterOptions{Name: activitymodel.ParseActivityFileActivity},
	)
	runner.RegisterActivityWithOptions(
		processing.FailImport, activity.RegisterOptions{Name: activitymodel.FailImportActivity},
	)
	runner.RegisterActivityWithOptions(
		processing.SaveActivity, activity.RegisterOptions{Name: activitymodel.SaveActivityName},
	)
}
