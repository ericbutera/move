package garmin

import (
	model "github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/integrations/garmin/workflows"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// Register only registers workflows and their required Temporal Activities.
// It must not enqueue workflows or perform any other work.
func Register(runner worker.Registry, extract model.ArchiveExtraction) {
	runner.RegisterWorkflowWithOptions(
		workflows.BulkUpload, workflow.RegisterOptions{Name: workflows.BulkUploadWorkflow},
	)
	runner.RegisterActivityWithOptions(
		extract, activity.RegisterOptions{Name: workflows.ExtractActivitiesActivity},
	)
}
