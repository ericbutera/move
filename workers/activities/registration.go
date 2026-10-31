package activities

import (
	activitymodel "github.com/ericbutera/move/internal/activities"
	storage "github.com/ericbutera/move/internal/storage/activities"
	"github.com/ericbutera/move/workers/activities/workflows"
	uploadworkflow "github.com/ericbutera/move/workers/activities/workflows/uploads"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// register registers the upload DAGs, shared processing DAG and their Activities on one worker.
func register(runner worker.Worker, store *storage.ActivityFiles,
	processing *Processor,
) {
	runner.RegisterWorkflowWithOptions(
		uploadworkflow.UploadActivity, workflow.RegisterOptions{Name: uploadworkflow.UploadActivityWorkflowName},
	)
	runner.RegisterWorkflowWithOptions(
		workflows.ProcessActivity, workflow.RegisterOptions{Name: workflows.ProcessActivityWorkflowName},
	)
	runner.RegisterActivityWithOptions(
		store.Prepare, activity.RegisterOptions{Name: uploadworkflow.ResolveFileActivity},
	)
	runner.RegisterActivityWithOptions(
		processing.ExtractMetadata, activity.RegisterOptions{Name: activitymodel.ExtractMetadataActivity},
	)
	runner.RegisterActivityWithOptions(
		processing.FailImport, activity.RegisterOptions{Name: activitymodel.FailImportActivity},
	)
	runner.RegisterActivityWithOptions(
		processing.SaveActivity, activity.RegisterOptions{Name: activitymodel.SaveActivityName},
	)
}
