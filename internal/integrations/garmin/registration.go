package garmin

import (
	"github.com/ericbutera/move/internal/integrations/garmin/workflows"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// Register only registers workflows and their required Temporal Activities.
// It must not enqueue workflows or perform any other work.
func Register(runner worker.Registry) {
	runner.RegisterWorkflowWithOptions(
		workflows.BulkUpload, workflow.RegisterOptions{Name: workflows.BulkUploadWorkflow},
	)
	runner.RegisterActivityWithOptions(
		ExtractActivities, activity.RegisterOptions{Name: workflows.ExtractActivitiesActivity},
	)
}
