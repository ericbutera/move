package uploads

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
	"go.temporal.io/sdk/temporal"
)

// ArchiveStatus reads native Temporal state/results. It never reparses or restarts an import.
func (service *Service) ArchiveStatus(ctx context.Context, owner uuid.UUID, id string) (models.ArchiveStatus, error) {
	provider, hash, err := parseArchiveID(id)
	if err != nil {
		return models.ArchiveStatus{}, err
	}

	source, err := service.bucket.ArchiveSource(ctx, owner, hash)
	if err != nil {
		return models.ArchiveStatus{}, err
	}

	result := models.ArchiveStatus{ID: id, Provider: provider, Filename: source.OriginalFilename, Status: "running"}
	workflowID := archiveWorkflowID(owner, id)
	description, err := service.temporal.DescribeWorkflowExecution(ctx, workflowID, "")

	if _, ok := errors.AsType[*serviceerror.NotFound](err); ok {
		result.Status = "retained"

		return result, nil
	}

	if err != nil {
		return result, err
	}

	switch description.GetWorkflowExecutionInfo().GetStatus() {
	case enums.WORKFLOW_EXECUTION_STATUS_RUNNING:
		return service.runningArchive(ctx, result, description)
	case enums.WORKFLOW_EXECUTION_STATUS_CANCELED, enums.WORKFLOW_EXECUTION_STATUS_TERMINATED:
		result.Status = "cancelled"

		return result, nil
	default:
		result.Status = "failed"
	}

	return service.archiveResult(ctx, result, workflowID, description.GetWorkflowExecutionInfo().GetExecution().GetRunId())
}

func (service *Service) archiveResult(ctx context.Context, result models.ArchiveStatus, workflowID, runID string,
) (models.ArchiveStatus, error) {
	var completed activity.ArchiveResult

	err := service.temporal.GetWorkflow(ctx, workflowID, runID).Get(ctx, &completed)

	var failure *temporal.ApplicationError
	switch {
	case errors.As(err, &failure) && failure.Type() == "ArchiveFailed":
		result.Message = failure.Message()

		if detailsErr := failure.Details(&completed); detailsErr != nil {
			return result, detailsErr
		}
	case err != nil:
		if _, ok := errors.AsType[*temporal.WorkflowExecutionError](err); !ok {
			return result, err
		}

		if errors.As(err, &failure) {
			result.Message = failure.Message()
		}

		return result, nil
	default:
		result.Status = "completed"
		if completed.Failed > 0 {
			result.Status = "partial"
		}
	}

	result.Summary = archiveSummary(completed)

	return result, nil
}

func archiveSummary(completed activity.ArchiveResult) *models.ArchiveSummary {
	return &models.ArchiveSummary{
		Total: completed.Total, Processed: completed.Processed,
		Failed: completed.Failed, Skipped: completed.Skipped, Errors: append([]activity.ArchiveError{}, completed.Errors...),
	}
}
