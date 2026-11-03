package uploads

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/google/uuid"
	enums "go.temporal.io/api/enums/v1"
	"go.temporal.io/api/serviceerror"
)

// History returns durable receipt rows and reconciles forcibly stopped workflows.
func (service *Service) History(ctx context.Context, owner uuid.UUID, request models.UploadListRequest,
) ([]activity.Upload, error) {
	rows, err := service.history.FindPage(ctx, owner, request)
	if err != nil {
		return nil, err
	}

	for index, upload := range rows {
		if index >= request.Limit {
			break
		}

		if upload.Status != "queued" && upload.Status != "processing" {
			continue
		}

		updated, err := service.reconcileUpload(ctx, owner, upload)
		if err != nil {
			continue // Keep the saved receipt visible during a workflow-service outage.
		}

		rows[index] = updated
	}

	return rows, nil
}

func (service *Service) reconcileUpload(ctx context.Context, owner uuid.UUID, upload activity.Upload,
) (activity.Upload, error) {
	// A receipt may be visible between its transaction commit and workflow acceptance.
	if upload.Status == "queued" && time.Since(upload.CreatedAt) < time.Minute {
		return upload, nil
	}

	description, err := service.temporal.DescribeWorkflowExecution(ctx, upload.ID.String(), "")
	if _, missing := errors.AsType[*serviceerror.NotFound](err); missing {
		upload.Status = "failed"
		upload.Message = new("Processing status is unavailable. Upload the file again.")
	} else if err != nil {
		return upload, err
	} else {
		switch description.GetWorkflowExecutionInfo().GetStatus() {
		case enums.WORKFLOW_EXECUTION_STATUS_RUNNING, enums.WORKFLOW_EXECUTION_STATUS_COMPLETED:
			return upload, nil // The final receipt activity precedes completion.
		case enums.WORKFLOW_EXECUTION_STATUS_CANCELED, enums.WORKFLOW_EXECUTION_STATUS_TERMINATED:
			upload.Status = "cancelled"
			upload.Message = new("Processing was cancelled.")
		default:
			upload.Status = "failed"
			upload.Message = new("The file could not be processed. Check it and upload it again.")
		}
	}

	err = service.history.Update(ctx,
		activity.UploadOutcome{
			Owner:   owner,
			ID:      upload.ID,
			Status:  upload.Status,
			Message: upload.Message,
		})

	return upload, err
}
