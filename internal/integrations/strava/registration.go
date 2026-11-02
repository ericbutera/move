package strava

import (
	"context"

	model "github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/integrations/strava/workflows"
	ingestion "github.com/ericbutera/move/workers/ingestion/workflows"
	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/worker"
	"go.temporal.io/sdk/workflow"
)

// Register only registers workflows and their required Temporal Activities.
// It must not enqueue workflows or perform any other work.
func Register(runner worker.Registry, extract model.ArchiveExtraction,
	loadJSON func(context.Context, model.Import) (string, error),
) {
	workflowsByName := map[string]any{
		workflows.ImportWorkflow:     workflows.Ingestion,
		workflows.BulkUploadWorkflow: workflows.BulkUpload,
		workflows.ConnectWorkflow:    workflows.Connect,
		workflows.DisconnectWorkflow: workflows.Disconnect,
		workflows.UpsertWorkflow:     workflows.Upsert,
	}
	for name, implementation := range workflowsByName {
		runner.RegisterWorkflowWithOptions(implementation, workflow.RegisterOptions{Name: name})
	}

	activitiesByName := map[string]any{
		ingestion.LoadJSONActivity:          loadJSON,
		workflows.FetchRawActivity:          FetchRawActivity,
		workflows.ExtractActivitiesActivity: extract,
		workflows.ConnectActivity:           AccountOperation,
		workflows.DisconnectActivity:        AccountOperation,
		workflows.UpsertActivity:            AccountOperation,
	}
	for name, implementation := range activitiesByName {
		runner.RegisterActivityWithOptions(implementation, activity.RegisterOptions{Name: name})
	}
}
