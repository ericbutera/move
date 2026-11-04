package workflows

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	ArchiveTaskQueue = "archive-preparation"
	PrepareArchive   = "archive.prepare"
	CleanupArchive   = "archive.cleanup"
)

// BulkUpload owns the workspace for the entire provider DAG, including all Continue-As-New batches.
// Originals remain retained forever; normal completion, failure and cancellation all run CleanupArchive.
func BulkUpload(ctx workflow.Context, source activity.Import,
	provider activity.Provider,
) (result activity.ArchiveResult, resultErr error) {
	if !provider.Valid() {
		return result, archivePayloadError(archive.Invalid("unsupported archive provider"))
	}

	if err := activity.ValidateArchivePayload(source); err != nil {
		return result, archivePayloadError(err)
	}

	info := workflow.GetInfo(ctx)
	identity := sha256.Sum256([]byte(info.WorkflowExecution.ID + "/" + info.WorkflowExecution.RunID))

	workspace := activity.ArchiveWorkspace{ID: hex.EncodeToString(identity[:])}
	if err := activity.ValidateArchivePayload([]any{source, workspace, activity.ArchiveCursor{}}); err != nil {
		return result, archivePayloadError(err)
	}

	defer func() {
		cleanupErr := cleanupArchive(ctx, source, workspace)
		if resultErr == nil {
			resultErr = archiveOutcomeError(
				"History import could not finish. Saved activities remain available", cleanupErr, result)
		} else if cleanupErr != nil {
			workflow.GetLogger(ctx).Error("Archive cleanup failed", "error", cleanupErr)
		}
	}()

	preparing := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		TaskQueue: ArchiveTaskQueue, StartToCloseTimeout: 30 * time.Minute,
		HeartbeatTimeout: 30 * time.Second, WaitForCancellation: true,
	})

	request := activity.PrepareArchiveRequest{Source: source, Workspace: workspace, Provider: provider}
	if err := activity.ValidateArchivePayload(request); err != nil {
		return result, archivePayloadError(err)
	}

	if err := workflow.ExecuteActivity(preparing, PrepareArchive, request).Get(preparing, nil); err != nil {
		return result, err
	}

	child := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
		WorkflowID: info.WorkflowExecution.ID + "/entries/" + workspace.ID, WaitForCancellation: true,
	})
	archiveWorkflow := BulkUploadWorkflow + "." + string(provider)
	resultErr = workflow.ExecuteChildWorkflow(child, archiveWorkflow, source, workspace, activity.ArchiveCursor{}).
		Get(child, &result)

	if !temporal.IsCanceledError(resultErr) && ctx.Err() == nil {
		update := workflow.ExecuteChildWorkflow(ctx, FinalizeImportWorkflow, source.UserID)
		if err := update.Get(ctx, nil); err != nil {
			workflow.GetLogger(ctx).Error("Archive saved; aggregate publication failed", "error", err)

			if resultErr == nil {
				resultErr = archiveOutcomeError(
					"Activities were saved, but fitness and achievements could not be updated", err, result)
			}
		}
	}

	return result, resultErr
}

func cleanupArchive(ctx workflow.Context, source activity.Import, workspace activity.ArchiveWorkspace) error {
	if err := activity.ValidateArchivePayload([]any{source, workspace}); err != nil {
		return archivePayloadError(err)
	}

	cleanup, cancel := workflow.NewDisconnectedContext(ctx)
	defer cancel()

	cleanup = workflow.WithActivityOptions(cleanup, workflow.ActivityOptions{
		TaskQueue: ArchiveTaskQueue, StartToCloseTimeout: 5 * time.Minute,
		HeartbeatTimeout: 30 * time.Second,
	})

	return workflow.ExecuteActivity(cleanup, CleanupArchive, source, workspace).Get(cleanup, nil)
}

// Preserve the existing report/counts when the enclosing operation fails after import.
func archiveOutcomeError(message string, err error, result activity.ArchiveResult) error {
	if err == nil || temporal.IsCanceledError(err) {
		return err
	}

	return temporal.NewNonRetryableApplicationError(message, "ArchiveFailed", err, result)
}
