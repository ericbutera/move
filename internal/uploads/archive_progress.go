package uploads

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"go.temporal.io/api/workflowservice/v1"
)

// Read only the active child and its existing in-memory counters. The root's
// native pending work identifies preparation, aggregate publication and cleanup.
func (service *Service) runningArchive(ctx context.Context, result models.ArchiveStatus,
	description *workflowservice.DescribeWorkflowExecutionResponse,
) (models.ArchiveStatus, error) {
	result.Message = "Starting history import…"

	for _, pending := range description.GetPendingActivities() {
		switch pending.GetActivityType().GetName() {
		case workflows.PrepareArchive:
			result.Message = "Preparing your archive…"
		case workflows.CleanupArchive:
			result.Message = "Removing temporary import files…"
		}
	}

	for _, child := range description.GetPendingChildren() {
		switch child.GetWorkflowTypeName() {
		case workflows.BulkUploadWorkflow + "." + string(result.Provider):
			result.Message = "Importing activities…"

			counts, err := service.temporal.QueryWorkflow(ctx, child.GetWorkflowId(), "", workflows.ArchiveProgressQuery)
			if err != nil {
				return result, err
			}

			var progress activity.ArchiveResult
			if err := counts.Get(&progress); err != nil {
				return result, err
			}

			result.Summary = archiveSummary(progress)
		case workflows.FinalizeImportWorkflow:
			result.Message = "Updating fitness and achievements…"
		}
	}

	return result, nil
}
