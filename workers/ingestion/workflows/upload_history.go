package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const RecordUploadOutcome = "upload.record-outcome"

// trackedUpload records progress and a durable terminal receipt around the shared child DAG.
func trackedUpload(ctx workflow.Context, source activity.Import) (string, error) {
	id, err := uuid.Parse(workflow.GetInfo(ctx).WorkflowExecution.ID)
	if err != nil {
		return "", temporal.NewNonRetryableApplicationError(
			"manual upload requires a receipt UUID", "InvalidUploadReceipt", err)
	}

	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 30 * time.Second})

	outcome := activity.UploadOutcome{ID: id, Owner: source.UserID, Status: "processing"}

	if err := workflow.ExecuteActivity(ctx, RecordUploadOutcome, outcome).Get(ctx, nil); err != nil {
		return "", err
	}

	recordingID, importErr := importManual(ctx, source)

	outcome.Status = "completed"

	outcome.ActivityID = new(activity.ID(source.UserID, source.SHA256))

	if importErr != nil {
		outcome.Status = "failed"

		outcome.ActivityID = nil

		outcome.Message = new("The file could not be processed. Check it and upload it again.")

		if temporal.IsCanceledError(importErr) {
			outcome.Status = "cancelled"

			outcome.Message = new("Processing was cancelled.")
		}
	}

	cleanup, _ := workflow.NewDisconnectedContext(ctx)

	if err := workflow.ExecuteActivity(cleanup, RecordUploadOutcome, outcome).Get(cleanup, nil); err != nil {
		return "", err
	}

	return recordingID, importErr
}

func importManual(ctx workflow.Context, source activity.Import) (string, error) {
	var id string

	err := workflow.ExecuteChildWorkflow(ctx, ImportWorkflow, source).Get(ctx, &id)

	return id, err
}
